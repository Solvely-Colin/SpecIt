package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/importer"
	"github.com/Solvely-Colin/specit/internal/spec"
)

var (
	importFrom   string
	importFile   string
	importOutput string
	importMerge  bool
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Generate a .spec from existing tool config files",
	RunE: func(cmd *cobra.Command, args []string) error {
		if importFrom != "" && importFile != "" {
			return fmt.Errorf("--from and --file are mutually exclusive")
		}
		if err := validateImportOutputPath(importOutput); err != nil {
			return err
		}

		registry := importer.DefaultRegistry()
		sources, err := resolveImportSources()
		if err != nil {
			return err
		}

		result := &spec.Spec{Version: "1.0"}
		for _, source := range sources {
			impl := registry.Get(source.Format)
			if impl == nil {
				return fmt.Errorf("unsupported import format: %s", source.Format)
			}

			partial, err := importSource(impl, source.Path)
			if err != nil {
				return fmt.Errorf("import %s from %s: %w", source.Format, source.Path, err)
			}

			mergeSpec(result, partial)
		}

		if importMerge && pathExists(importOutput) {
			existing, err := spec.Load(importOutput)
			if err != nil {
				return fmt.Errorf("load existing spec %q: %w", importOutput, err)
			}
			mergeSpec(existing, result)
			result = existing
		}

		if result.Version == "" {
			result.Version = "1.0"
		}

		if !importMerge && pathExists(importOutput) {
			backupPath, err := backupFile(importOutput)
			if err != nil {
				return fmt.Errorf("backup existing output %q: %w", importOutput, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Backed up existing %s to %s\n", importOutput, backupPath)
		}
		if err := result.Save(importOutput); err != nil {
			return err
		}

		for _, source := range sources {
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Imported %s from %s\n", source.Format, source.Path)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Wrote %s\n", importOutput)
		return nil
	},
}

func init() {
	importCmd.Flags().StringVar(&importFrom, "from", "", "Source format or known file name (agents.md, claude, cursor, windsurf, cline, copilot)")
	importCmd.Flags().StringVar(&importFile, "file", "", "Path to a specific source file")
	importCmd.Flags().StringVar(&importOutput, "output", ".spec", "Output .spec path")
	importCmd.Flags().BoolVar(&importMerge, "merge", false, "Merge into existing output file instead of overwriting")
	rootCmd.AddCommand(importCmd)
}

func resolveImportSources() ([]importer.DetectedSource, error) {
	if importFile != "" {
		format, ok := importer.DetectFormatFromPath(importFile)
		if !ok {
			return nil, fmt.Errorf("cannot infer format from --file path %q", importFile)
		}
		return []importer.DetectedSource{{Format: format, Path: importFile}}, nil
	}

	if importFrom != "" {
		source, err := importer.ResolveFrom(".", importFrom)
		if err != nil {
			return nil, err
		}
		if !pathExists(source.Path) {
			return nil, fmt.Errorf("source path does not exist: %s", source.Path)
		}
		return []importer.DetectedSource{source}, nil
	}

	sources := importer.DetectConfigs(".")
	if len(sources) == 0 {
		return nil, fmt.Errorf("no supported config files detected")
	}
	return sources, nil
}

func importSource(impl importer.Importer, sourcePath string) (*spec.Spec, error) {
	if isSymlink(sourcePath) {
		return nil, fmt.Errorf("refusing to import from symlinked source %q", sourcePath)
	}

	if isDir(sourcePath) {
		if impl.Format() != importer.FormatCursor {
			return nil, fmt.Errorf("directory source is only supported for cursor rules")
		}

		entries, err := os.ReadDir(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("read directory %q: %w", sourcePath, err)
		}

		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".mdc" {
				continue
			}
			names = append(names, entry.Name())
		}
		sort.Strings(names)
		if len(names) == 0 {
			return nil, fmt.Errorf("no .mdc rule files found in %q", sourcePath)
		}

		merged := &spec.Spec{Version: "1.0"}
		for _, name := range names {
			path := filepath.Join(sourcePath, name)
			if isSymlink(path) {
				return nil, fmt.Errorf("refusing to import from symlinked source file %q", path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("read %q: %w", path, err)
			}
			part, err := impl.Import(data)
			if err != nil {
				return nil, fmt.Errorf("parse %q: %w", path, err)
			}
			mergeSpec(merged, part)
		}
		return merged, nil
	}

	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", sourcePath, err)
	}
	return impl.Import(data)
}

func mergeSpec(dst, src *spec.Spec) {
	if dst == nil || src == nil {
		return
	}

	if dst.Version == "" {
		dst.Version = src.Version
	}
	if dst.Project.Name == "" {
		dst.Project.Name = src.Project.Name
	}
	if dst.Project.Description == "" {
		dst.Project.Description = src.Project.Description
	}
	dst.Project.Goals = appendDedupStrings(dst.Project.Goals, src.Project.Goals)
	dst.Project.NonGoals = appendDedupStrings(dst.Project.NonGoals, src.Project.NonGoals)

	if src.Domain != nil {
		if dst.Domain == nil {
			dst.Domain = &spec.Domain{}
		}
		if dst.Domain.Context == "" {
			dst.Domain.Context = src.Domain.Context
		}
		for _, concept := range src.Domain.Concepts {
			if strings.TrimSpace(concept.Name) == "" {
				continue
			}
			if !hasConcept(dst.Domain.Concepts, concept) {
				dst.Domain.Concepts = append(dst.Domain.Concepts, concept)
			}
		}
		if dst.Domain.Terminology == nil {
			dst.Domain.Terminology = map[string]string{}
		}
		for key, value := range src.Domain.Terminology {
			if _, ok := dst.Domain.Terminology[key]; !ok {
				dst.Domain.Terminology[key] = value
			}
		}
	}

	if src.Architecture != nil {
		if dst.Architecture == nil {
			dst.Architecture = &spec.Architecture{}
		}
		dst.Architecture.Patterns = appendDedupStrings(dst.Architecture.Patterns, src.Architecture.Patterns)
		if dst.Architecture.Structure == "" {
			dst.Architecture.Structure = src.Architecture.Structure
		}
		if dst.Architecture.DataFlow == "" {
			dst.Architecture.DataFlow = src.Architecture.DataFlow
		}
		for _, module := range src.Architecture.Modules {
			if strings.TrimSpace(module.Name) == "" {
				continue
			}
			if !hasModule(dst.Architecture.Modules, module.Name) {
				dst.Architecture.Modules = append(dst.Architecture.Modules, module)
			}
		}
		for _, service := range src.Architecture.Services {
			if strings.TrimSpace(service.Name) == "" {
				continue
			}
			if !hasService(dst.Architecture.Services, service.Name) {
				dst.Architecture.Services = append(dst.Architecture.Services, service)
			}
		}
	}

	if src.Stack != nil {
		if dst.Stack == nil {
			dst.Stack = &spec.Stack{}
		}
		dst.Stack.Languages = appendDedupStrings(dst.Stack.Languages, src.Stack.Languages)
		dst.Stack.Frameworks = appendDedupStrings(dst.Stack.Frameworks, src.Stack.Frameworks)
		dst.Stack.Databases = appendDedupStrings(dst.Stack.Databases, src.Stack.Databases)
		dst.Stack.Infrastructure = appendDedupStrings(dst.Stack.Infrastructure, src.Stack.Infrastructure)
		dst.Stack.BuildTools = appendDedupStrings(dst.Stack.BuildTools, src.Stack.BuildTools)
		if dst.Stack.PackageManager == "" {
			dst.Stack.PackageManager = src.Stack.PackageManager
		}
		if dst.Stack.Deployment == "" {
			dst.Stack.Deployment = src.Stack.Deployment
		}
	}

	if src.Style != nil {
		if dst.Style == nil {
			dst.Style = &spec.Style{}
		}
		if dst.Style.Formatting == nil {
			dst.Style.Formatting = map[string]string{}
		}
		for key, value := range src.Style.Formatting {
			if _, ok := dst.Style.Formatting[key]; !ok {
				dst.Style.Formatting[key] = value
			}
		}
		if dst.Style.Naming == nil {
			dst.Style.Naming = map[string]string{}
		}
		for key, value := range src.Style.Naming {
			if _, ok := dst.Style.Naming[key]; !ok {
				dst.Style.Naming[key] = value
			}
		}
		dst.Style.FileOrg = appendDedupStrings(dst.Style.FileOrg, src.Style.FileOrg)
		dst.Style.Patterns = appendDedupStrings(dst.Style.Patterns, src.Style.Patterns)
		if dst.Style.ImportOrdering == "" {
			dst.Style.ImportOrdering = src.Style.ImportOrdering
		}
	}

	if src.Constraints != nil {
		if dst.Constraints == nil {
			dst.Constraints = &spec.Constraints{}
		}
		dst.Constraints.Always = appendDedupStrings(dst.Constraints.Always, src.Constraints.Always)
		dst.Constraints.Never = appendDedupStrings(dst.Constraints.Never, src.Constraints.Never)
		dst.Constraints.Security = appendDedupStrings(dst.Constraints.Security, src.Constraints.Security)
		dst.Constraints.Performance = appendDedupStrings(dst.Constraints.Performance, src.Constraints.Performance)
		dst.Constraints.Accessibility = appendDedupStrings(dst.Constraints.Accessibility, src.Constraints.Accessibility)
		if dst.Constraints.Custom == nil {
			dst.Constraints.Custom = map[string]string{}
		}
		for key, value := range src.Constraints.Custom {
			if _, ok := dst.Constraints.Custom[key]; !ok {
				dst.Constraints.Custom[key] = value
			}
		}
	}

	for _, phase := range src.Phases {
		if strings.TrimSpace(phase.Name) == "" {
			continue
		}
		index := findPhaseIndex(dst.Phases, phase.Name)
		if index == -1 {
			dst.Phases = append(dst.Phases, phase)
			continue
		}
		if dst.Phases[index].Description == "" {
			dst.Phases[index].Description = phase.Description
		}
		if dst.Phases[index].Status == "" {
			dst.Phases[index].Status = phase.Status
		}
		dst.Phases[index].Tasks = appendDedupStrings(dst.Phases[index].Tasks, phase.Tasks)
	}

	if src.Agents != nil {
		if dst.Agents == nil {
			dst.Agents = &spec.Agents{}
		}
		dst.Agents.Rules = appendDedupStrings(dst.Agents.Rules, src.Agents.Rules)
		for _, boundary := range src.Agents.Boundaries {
			if strings.TrimSpace(boundary.Name) == "" || hasBoundary(dst.Agents.Boundaries, boundary.Name) {
				continue
			}
			dst.Agents.Boundaries = append(dst.Agents.Boundaries, boundary)
		}
	}

	if len(src.Extensions) > 0 {
		if dst.Extensions == nil {
			dst.Extensions = map[string]any{}
		}
		mergeAnyMap(dst.Extensions, src.Extensions)
	}
}

func appendDedupStrings(dst []string, incoming []string) []string {
	seen := make(map[string]struct{}, len(dst))
	for _, item := range dst {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		seen[trimmed] = struct{}{}
	}
	for _, item := range incoming {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		dst = append(dst, trimmed)
	}
	return dst
}

func mergeAnyMap(dst map[string]any, src map[string]any) {
	for key, value := range src {
		existing, ok := dst[key]
		if !ok {
			dst[key] = value
			continue
		}

		srcMap, srcIsMap := value.(map[string]any)
		dstMap, dstIsMap := existing.(map[string]any)
		if srcIsMap && dstIsMap {
			mergeAnyMap(dstMap, srcMap)
		}
	}
}

func hasConcept(concepts []spec.Concept, target spec.Concept) bool {
	for _, concept := range concepts {
		if strings.EqualFold(strings.TrimSpace(concept.Name), strings.TrimSpace(target.Name)) {
			return true
		}
	}
	return false
}

func hasModule(modules []spec.Module, name string) bool {
	for _, module := range modules {
		if strings.EqualFold(strings.TrimSpace(module.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func hasService(services []spec.Service, name string) bool {
	for _, service := range services {
		if strings.EqualFold(strings.TrimSpace(service.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func hasBoundary(boundaries []spec.AgentBoundary, name string) bool {
	for _, boundary := range boundaries {
		if strings.EqualFold(strings.TrimSpace(boundary.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func findPhaseIndex(phases []spec.Phase, name string) int {
	for idx, phase := range phases {
		if strings.EqualFold(strings.TrimSpace(phase.Name), strings.TrimSpace(name)) {
			return idx
		}
	}
	return -1
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func validateImportOutputPath(path string) error {
	if !isSymlink(path) {
		return nil
	}
	return fmt.Errorf("output path %q must not be a symlink", path)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isSymlink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

func backupFile(path string) (string, error) {
	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()

	backupPath := fmt.Sprintf("%s.bak.%s", path, time.Now().UTC().Format("20060102T150405Z"))
	dst, err := os.OpenFile(backupPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}
	return backupPath, nil
}
