package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/planning"
	"github.com/Solvely-Colin/specit/internal/spec"
)

var (
	planningFile string

	planningSaveFramework    string
	planningSaveID           string
	planningSaveLabel        string
	planningSaveSummary      string
	planningSaveGoals        []string
	planningSaveConstraints  []string
	planningSaveDeliverables []string
	planningSaveActivate     bool
)

var planningCmd = &cobra.Command{
	Use:   "planning",
	Short: "Manage saved planning profiles inside a .spec",
}

var planningListCmd = &cobra.Command{
	Use:   "list",
	Short: "List saved planning profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := spec.Load(planningFile)
		if err != nil {
			return err
		}

		if s.Planning == nil || len(s.Planning.Profiles) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No planning profiles saved.")
			return nil
		}

		active := s.Planning.ActiveProfile
		for _, profile := range s.Planning.Profiles {
			prefix := " "
			if profile.ID == active {
				prefix = "*"
			}
			label := strings.TrimSpace(profile.Label)
			if label == "" {
				label = profile.Framework
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s (%s)\n", prefix, profile.ID, label)
			if strings.TrimSpace(profile.Summary) != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", strings.TrimSpace(profile.Summary))
			}
			if len(profile.Deliverables) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "  deliverables: %s\n", strings.Join(profile.Deliverables, ", "))
			}
		}

		return nil
	},
}

var planningUseCmd = &cobra.Command{
	Use:   "use <profile>",
	Short: "Set the active planning profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := spec.Load(planningFile)
		if err != nil {
			return err
		}

		if s.Planning == nil || len(s.Planning.Profiles) == 0 {
			return fmt.Errorf("no planning profiles found in %s", planningFile)
		}

		profile, ok := findPlanningProfile(s.Planning, args[0])
		if !ok {
			return fmt.Errorf("planning profile %q not found", args[0])
		}

		s.Planning.ActiveProfile = profile.ID
		if err := s.Save(planningFile); err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "✓ Active planning profile set to %s\n", profile.ID)
		return nil
	},
}

var planningSaveCmd = &cobra.Command{
	Use:   "save",
	Short: "Create or update a planning profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(planningSaveFramework) == "" {
			return fmt.Errorf("--framework is required")
		}

		s, err := spec.Load(planningFile)
		if err != nil {
			return err
		}

		if s.Planning == nil {
			s.Planning = &spec.Planning{}
		}

		profile := buildPlanningProfileFromFlags(s)
		upsertPlanningProfile(&s.Planning.Profiles, profile)
		if planningSaveActivate || strings.TrimSpace(s.Planning.ActiveProfile) == "" {
			s.Planning.ActiveProfile = profile.ID
		}

		if err := s.Save(planningFile); err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "✓ Saved planning profile %s\n", profile.ID)
		if s.Planning.ActiveProfile == profile.ID {
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Active planning profile is %s\n", profile.ID)
		}
		return nil
	},
}

func init() {
	planningCmd.PersistentFlags().StringVar(&planningFile, "file", ".spec", "Path to .spec file")

	planningSaveCmd.Flags().StringVar(&planningSaveFramework, "framework", "", "Planning framework (for example: specit, gsd, gsd-2)")
	planningSaveCmd.Flags().StringVar(&planningSaveID, "id", "", "Stable planning profile id (defaults from framework)")
	planningSaveCmd.Flags().StringVar(&planningSaveLabel, "label", "", "Human-friendly label")
	planningSaveCmd.Flags().StringVar(&planningSaveSummary, "summary", "", "Short planning summary")
	planningSaveCmd.Flags().StringSliceVar(&planningSaveGoals, "goal", nil, "Planning goal; repeat flag to add multiple")
	planningSaveCmd.Flags().StringSliceVar(&planningSaveConstraints, "constraint", nil, "Planning constraint; repeat flag to add multiple")
	planningSaveCmd.Flags().StringSliceVar(&planningSaveDeliverables, "deliverable", nil, "Planning deliverable; repeat flag to add multiple")
	planningSaveCmd.Flags().BoolVar(&planningSaveActivate, "activate", false, "Set this profile as active after saving")

	planningCmd.AddCommand(planningListCmd)
	planningCmd.AddCommand(planningUseCmd)
	planningCmd.AddCommand(planningSaveCmd)
	rootCmd.AddCommand(planningCmd)
}

func buildPlanningProfileFromFlags(s *spec.Spec) spec.PlanningProfile {
	framework := planning.Normalize(strings.TrimSpace(planningSaveFramework))
	id := strings.TrimSpace(planningSaveID)
	if id == "" {
		id = planningProfileID(framework)
	}

	existing, ok := existingPlanningProfile(s, id, framework)
	if !ok {
		existing = spec.PlanningProfile{
			ID:        id,
			Framework: framework,
			Label:     planningProfileLabel(framework),
			Summary:   defaultPlanningSummary(framework),
		}
		if len(planningSaveDeliverables) == 0 {
			existing.Deliverables = defaultDeliverablesForFramework(framework)
		}
	}

	existing.ID = id
	existing.Framework = framework
	if strings.TrimSpace(planningSaveLabel) != "" {
		existing.Label = strings.TrimSpace(planningSaveLabel)
	}
	if strings.TrimSpace(planningSaveSummary) != "" {
		existing.Summary = strings.TrimSpace(planningSaveSummary)
	}
	if len(planningSaveGoals) > 0 {
		existing.Goals = dedupeValues(planningSaveGoals)
	}
	if len(planningSaveConstraints) > 0 {
		existing.Constraints = dedupeValues(planningSaveConstraints)
	}
	if len(planningSaveDeliverables) > 0 {
		existing.Deliverables = dedupeValues(planningSaveDeliverables)
	}
	if len(existing.Deliverables) == 0 {
		existing.Deliverables = defaultDeliverablesForFramework(framework)
	}
	if strings.TrimSpace(existing.Label) == "" {
		existing.Label = planningProfileLabel(framework)
	}
	if strings.TrimSpace(existing.Summary) == "" {
		existing.Summary = defaultPlanningSummary(framework)
	}

	return existing
}

func findPlanningProfile(planning *spec.Planning, query string) (spec.PlanningProfile, bool) {
	if planning == nil {
		return spec.PlanningProfile{}, false
	}
	query = strings.TrimSpace(query)
	for _, profile := range planning.Profiles {
		if profile.ID == query || profile.Framework == query {
			return profile, true
		}
	}
	return spec.PlanningProfile{}, false
}

func existingPlanningProfile(s *spec.Spec, id, framework string) (spec.PlanningProfile, bool) {
	if s == nil || s.Planning == nil {
		return spec.PlanningProfile{}, false
	}
	for _, profile := range s.Planning.Profiles {
		if profile.ID == id || profile.Framework == framework {
			return profile, true
		}
	}
	return spec.PlanningProfile{}, false
}

func upsertPlanningProfile(profiles *[]spec.PlanningProfile, profile spec.PlanningProfile) {
	if profiles == nil {
		return
	}
	for i := range *profiles {
		existing := (*profiles)[i]
		if existing.ID == profile.ID || existing.Framework == profile.Framework {
			(*profiles)[i] = profile
			return
		}
	}
	*profiles = append(*profiles, profile)
}

func dedupeValues(items []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func normalizePlanningFramework(raw string) string {
	return planning.Normalize(raw)
}

func planningProfileID(framework string) string {
	return planning.Normalize(framework)
}

func planningProfileLabel(framework string) string {
	return planning.Label(framework)
}

func defaultPlanningSummary(framework string) string {
	return planning.Summary(framework)
}

func defaultDeliverablesForFramework(framework string) []string {
	return planning.DefaultDeliverables(framework)
}

func sanitizePlanningID(raw string) string {
	return planning.Normalize(raw)
}
