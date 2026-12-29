package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const manifestName = ".tresor-manifest.json"

type manifest struct {
	schema int
	target string
	files  map[string]string
}

func (m manifest) bytes() ([]byte, error) {
	payload := map[string]any{"schema": m.schema, "target": m.target, "files": m.files}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return append(data, '\n'), nil
}

func (g generator) decodeManifest(data []byte) (manifest, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return manifest{}, err
	}
	value := manifest{files: make(map[string]string)}
	schemaRaw, ok := raw["schema"]
	if !ok {
		return manifest{}, errors.New("missing schema field")
	}
	if err := json.Unmarshal(schemaRaw, &value.schema); err != nil {
		return manifest{}, errors.New("schema must be an integer")
	}
	targetRaw, ok := raw["target"]
	if !ok {
		return manifest{}, errors.New("missing target field")
	}
	if err := json.Unmarshal(targetRaw, &value.target); err != nil {
		return manifest{}, errors.New("target must be a string")
	}
	if filesRaw, ok := raw["files"]; ok {
		if err := json.Unmarshal(filesRaw, &value.files); err != nil {
			return manifest{}, errors.New("files must be an object of path hashes")
		}
	}
	if value.files == nil {
		value.files = make(map[string]string)
	}
	return value, nil
}

type targetPlan struct {
	id            string
	files         map[string][]byte
	manifest      manifest
	manifestBytes []byte
}

type generator struct {
	root  string
	force bool
	check bool
}

type generatorResult struct {
	id        string
	changed   int
	removed   int
	unchanged int
	checked   bool
}

type plannedWrite struct {
	rel      string
	dest     string
	content  []byte
	remove   bool
	existed  bool
	original []byte
	mode     os.FileMode
}

func (g generator) plan(item target, themes []theme, defaultId string) (targetPlan, error) {
	result := targetPlan{id: item.id(), files: make(map[string][]byte), manifest: manifest{schema: 1, target: item.id(), files: make(map[string]string)}}
	var files []outputFile
	var err error
	if batch, ok := item.(batchTarget); ok {
		files, err = batch.generateBatch(themes, defaultId)
	} else if len(themes) == 1 {
		files, err = item.generate(themes[0])
	} else {
		err = fmt.Errorf("target does not support multiple themes")
	}
	if err != nil {
		return result, fmt.Errorf("%s target: %w", item.id(), err)
	}
	for _, file := range files {
		if err := g.validateRelativePath(file.path); err != nil {
			return result, fmt.Errorf("%s target: %w", item.id(), err)
		}
		if file.path == manifestName {
			return result, fmt.Errorf("%s target: output path %q is reserved", item.id(), file.path)
		}
		if _, exists := result.files[file.path]; exists {
			return result, fmt.Errorf("%s target: duplicate output path %q", item.id(), file.path)
		}
		result.files[file.path] = file.content
		result.manifest.files[file.path] = g.digest(file.content)
	}
	data, err := result.manifest.bytes()
	if err != nil {
		return result, err
	}
	result.manifestBytes = data
	return result, nil
}

func (g generator) validateRelativePath(rel string) error {
	if rel == "" {
		return errors.New("empty output path")
	}
	if strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") || filepath.IsAbs(rel) {
		return fmt.Errorf("output path %q must be relative and use forward slashes", rel)
	}
	cleaned := filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	if cleaned != rel || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("output path %q escapes the target directory", rel)
	}
	return nil
}

func (g generator) digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (g generator) readManifest(targetDir string, targetID string) (manifest, []byte, bool, error) {
	var empty manifest
	path := filepath.Join(targetDir, manifestName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return empty, nil, false, nil
		}
		return empty, nil, false, fmt.Errorf("read manifest: %w", err)
	}
	value, decodeErr := g.decodeManifest(data)
	if decodeErr != nil {
		return empty, data, true, fmt.Errorf("%s is not a valid tresor manifest: %w", path, decodeErr)
	}
	if value.schema != 1 {
		return empty, data, true, fmt.Errorf("%s uses unsupported manifest schema %d", path, value.schema)
	}
	if value.target != targetID {
		return empty, data, true, fmt.Errorf("%s belongs to target %q, not %q", path, value.target, targetID)
	}
	return value, data, true, nil
}

func (g generator) sortedFileKeys(values map[string][]byte) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (g generator) sortedManifestKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (g generator) readExistingFile(dest string) ([]byte, os.FileMode, bool, error) {
	info, err := os.Stat(dest)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, false, nil
		}
		return nil, 0, false, fmt.Errorf("stat %s: %w", dest, err)
	}
	if info.IsDir() {
		return nil, info.Mode().Perm(), true, fmt.Errorf("%s: destination is a directory; remove it before generating", dest)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		return nil, 0, false, fmt.Errorf("read %s: %w", dest, err)
	}
	return data, info.Mode().Perm(), true, nil
}

func (g generator) generateTarget(item target, t theme) (generatorResult, error) {
	return g.generateBatchTarget(item, []theme{t}, (packer{}).id(t))
}

func (g generator) generateBatchTarget(item target, themes []theme, defaultId string) (generatorResult, error) {
	result := generatorResult{id: item.id(), checked: g.check}
	plan, err := g.plan(item, themes, defaultId)
	if err != nil {
		return result, err
	}
	targetDir := filepath.Join(g.root, plan.id)
	oldManifest, oldManifestBytes, hasOldManifest, err := g.readManifest(targetDir, plan.id)
	if err != nil {
		return result, err
	}
	if !hasOldManifest {
		oldManifest = manifest{schema: 1, target: plan.id, files: make(map[string]string)}
	}

	var writes []plannedWrite
	var removals []plannedWrite
	var conflicts []string
	var drift []string

	for _, rel := range g.sortedFileKeys(plan.files) {
		content := plan.files[rel]
		dest := filepath.Join(targetDir, filepath.FromSlash(rel))
		existing, mode, exists, readErr := g.readExistingFile(dest)
		if readErr != nil {
			return result, readErr
		}
		if !exists {
			if g.check {
				drift = append(drift, rel+" (missing)")
				continue
			}
			writes = append(writes, plannedWrite{rel: rel, dest: dest, content: content})
			continue
		}
		oldHash, managed := oldManifest.files[rel]
		oldUnchanged := managed && g.digest(existing) == oldHash
		sameContent := string(existing) == string(content)

		if g.check {
			if !sameContent {
				drift = append(drift, rel+" (content differs)")
			} else if !managed {
				drift = append(drift, rel+" (not managed by tresor)")
			} else if !oldUnchanged {
				drift = append(drift, rel+" (manifest hash differs)")
			} else {
				result.unchanged++
			}
			continue
		}
		if sameContent && managed {
			result.unchanged++
			continue
		}
		if sameContent && !managed {
			if !g.force {
				conflicts = append(conflicts, fmt.Sprintf("%s: file is not managed by tresor", filepath.ToSlash(filepath.Join(plan.id, rel))))
				continue
			}
			writes = append(writes, plannedWrite{rel: rel, dest: dest, content: content, existed: true, original: existing, mode: mode})
			continue
		}
		if !oldUnchanged && !g.force {
			conflicts = append(conflicts, fmt.Sprintf("%s: file is modified or not managed by tresor", filepath.ToSlash(filepath.Join(plan.id, rel))))
			continue
		}
		writes = append(writes, plannedWrite{rel: rel, dest: dest, content: content, existed: true, original: existing, mode: mode})
	}

	for _, rel := range g.sortedManifestKeys(oldManifest.files) {
		if _, stillGenerated := plan.files[rel]; stillGenerated {
			continue
		}
		if err := g.validateRelativePath(rel); err != nil {
			if g.check {
				drift = append(drift, rel+" (unsafe manifest path)")
			} else if !g.force {
				conflicts = append(conflicts, fmt.Sprintf("%s: stale manifest path is unsafe; use --force to discard the manifest entry", rel))
			}
			continue
		}
		dest := filepath.Join(targetDir, filepath.FromSlash(rel))
		existing, mode, exists, readErr := g.readExistingFile(dest)
		if readErr != nil {
			if g.check {
				drift = append(drift, rel+" (stale path is not a file)")
				continue
			}
			conflicts = append(conflicts, fmt.Sprintf("%s: stale path cannot be removed: %v", rel, readErr))
			continue
		}
		if !exists {
			continue
		}
		if g.check {
			drift = append(drift, rel+" (stale generated file)")
			continue
		}
		if g.digest(existing) != oldManifest.files[rel] && !g.force {
			conflicts = append(conflicts, fmt.Sprintf("%s: stale generated file has local edits", filepath.ToSlash(filepath.Join(plan.id, rel))))
			continue
		}
		removals = append(removals, plannedWrite{rel: rel, dest: dest, remove: true, existed: true, original: existing, mode: mode})
	}

	manifestPath := filepath.Join(targetDir, manifestName)
	if g.check {
		if len(oldManifestBytes) == 0 || string(oldManifestBytes) != string(plan.manifestBytes) {
			drift = append(drift, manifestName+" (manifest differs)")
		}
		if len(drift) > 0 {
			sort.Strings(drift)
			return result, fmt.Errorf("%s output is out of date:\n  %s", plan.id, strings.Join(drift, "\n  "))
		}
		return result, nil
	}

	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		return result, fmt.Errorf("refusing to overwrite %s output:\n  %s\nUse --force to replace these files", plan.id, strings.Join(conflicts, "\n  "))
	}

	manifestNeedsWrite := len(oldManifestBytes) == 0 || string(oldManifestBytes) != string(plan.manifestBytes)
	if err := g.applyPlan(writes, removals, manifestPath, plan.manifestBytes, manifestNeedsWrite); err != nil {
		return result, err
	}
	result.changed = len(writes)
	result.removed = len(removals)
	return result, nil
}

func (g generator) applyPlan(writes []plannedWrite, removals []plannedWrite, manifestPath string, manifestBytes []byte, writeManifest bool) error {
	var appliedWrites []plannedWrite
	var appliedRemovals []plannedWrite
	for _, change := range removals {
		if err := os.Remove(change.dest); err != nil && !os.IsNotExist(err) {
			rollbackErr := g.rollback(appliedWrites, appliedRemovals)
			return g.withRollbackError(fmt.Errorf("remove stale file %s: %w", change.dest, err), rollbackErr)
		}
		appliedRemovals = append(appliedRemovals, change)
	}
	for _, change := range writes {
		if err := g.writeAtomic(change.dest, change.content); err != nil {
			rollbackErr := g.rollback(appliedWrites, appliedRemovals)
			return g.withRollbackError(err, rollbackErr)
		}
		appliedWrites = append(appliedWrites, change)
	}
	if writeManifest {
		if err := g.writeAtomic(manifestPath, manifestBytes); err != nil {
			rollbackErr := g.rollback(appliedWrites, appliedRemovals)
			return g.withRollbackError(err, rollbackErr)
		}
	}
	return nil
}

func (g generator) withRollbackError(primary error, rollback error) error {
	if rollback == nil {
		return primary
	}
	return fmt.Errorf("%w (rollback also failed: %v)", primary, rollback)
}

func (g generator) rollback(writes []plannedWrite, removals []plannedWrite) error {
	var problems []string
	for i := len(writes) - 1; i >= 0; i-- {
		change := writes[i]
		if !change.existed {
			if err := os.Remove(change.dest); err != nil && !os.IsNotExist(err) {
				problems = append(problems, fmt.Sprintf("remove %s: %v", change.dest, err))
			}
			continue
		}
		if err := g.restoreFile(change.dest, change.original, change.mode); err != nil {
			problems = append(problems, err.Error())
		}
	}
	for i := len(removals) - 1; i >= 0; i-- {
		change := removals[i]
		if !change.existed {
			continue
		}
		if err := g.restoreFile(change.dest, change.original, change.mode); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func (g generator) restoreFile(dest string, data []byte, mode os.FileMode) error {
	if err := g.writeAtomic(dest, data); err != nil {
		return err
	}
	if mode != 0 {
		if err := os.Chmod(dest, mode); err != nil {
			return fmt.Errorf("chmod %s: %w", dest, err)
		}
	}
	return nil
}

func (g generator) writeAtomic(dest string, data []byte) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	temp, err := os.CreateTemp(dir, ".tresor-*")
	if err != nil {
		return fmt.Errorf("create temporary file in %s: %w", dir, err)
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempName)
		return fmt.Errorf("write %s: %w", dest, err)
	}
	if err := temp.Chmod(0o644); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempName)
		return fmt.Errorf("chmod %s: %w", dest, err)
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return fmt.Errorf("close %s: %w", dest, err)
	}
	if err := os.Rename(tempName, dest); err != nil {
		_ = os.Remove(tempName)
		return fmt.Errorf("replace %s: %w", dest, err)
	}
	return nil
}

func (g generator) summary(result generatorResult) string {
	if result.checked {
		return result.id + ": up to date"
	}
	parts := make([]string, 0, 4)
	parts = append(parts, fmt.Sprintf("%d written", result.changed))
	if result.removed > 0 {
		parts = append(parts, fmt.Sprintf("%d removed", result.removed))
	}
	parts = append(parts, fmt.Sprintf("%d unchanged", result.unchanged))
	return result.id + ": " + strings.Join(parts, ", ")
}
