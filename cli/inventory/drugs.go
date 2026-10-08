package inventory

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func drugsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drugs",
		Short: "Manage the drug catalog",
		Long: `Manage drugs on their own, with no stock yet — for cataloging a drug
into the formulary before any inventory_items row exists for it. The common
case (a new drug alongside its initial stock) goes through
'tabibu inventory items create' instead.`,
	}
	cmd.AddCommand(drugsCreateCmd(), drugsListCmd(), drugsGetCmd())
	return cmd
}

func drugsCreateCmd() *cobra.Command {
	var (
		genericName, strength, dosageForm string
		therapeuticClass, scheduleClass   string
		isControlled                      bool
		conceptID                         int
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Catalog a drug (no stock yet)",
		Example: `  tabibu inventory drugs create
  tabibu inventory drugs create --generic-name Ibuprofen --concept-id 1001 --strength "200mg"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory drugs create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}

			preset := map[string]any{}
			if cmd.Flags().Changed("generic-name") {
				preset["generic_name"] = genericName
			}
			if cmd.Flags().Changed("concept-id") {
				preset["concept_id"] = conceptID
			}
			if cmd.Flags().Changed("strength") {
				preset["strength"] = strength
			}
			if cmd.Flags().Changed("dosage-form") {
				preset["dosage_form"] = dosageForm
			}
			if cmd.Flags().Changed("therapeutic-class") {
				preset["therapeutic_class"] = therapeuticClass
			}
			if cmd.Flags().Changed("schedule-class") {
				preset["schedule_class"] = scheduleClass
			}
			if cmd.Flags().Changed("is-controlled") {
				preset["is_controlled"] = isControlled
			}

			fields := []cli.Field{
				{Key: "generic_name", Title: "Generic name", Kind: cli.FieldString, Required: true},
				{Key: "concept_id", Title: "Concept ID", Kind: cli.FieldInt, Required: true},
				{Key: "strength", Title: "Strength (e.g. 500mg)", Kind: cli.FieldString},
				{Key: "dosage_form", Title: "Dosage form (e.g. tablet)", Kind: cli.FieldString},
				{Key: "therapeutic_class", Title: "Therapeutic class", Kind: cli.FieldString},
				{Key: "schedule_class", Title: "Schedule class", Kind: cli.FieldString},
				{Key: "is_controlled", Title: "Controlled substance?", Kind: cli.FieldBool},
			}
			values, err := cli.RunForm(fields, preset)
			if err != nil {
				return err
			}

			resp, err := client.Do(http.MethodPost, "/inventory/drugs", values, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory drugs create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&genericName, "generic-name", "", "generic name")
	c.Flags().IntVar(&conceptID, "concept-id", 0, "concept id")
	c.Flags().StringVar(&strength, "strength", "", "strength (e.g. 500mg)")
	c.Flags().StringVar(&dosageForm, "dosage-form", "", "dosage form (e.g. tablet)")
	c.Flags().StringVar(&therapeuticClass, "therapeutic-class", "", "therapeutic class")
	c.Flags().StringVar(&scheduleClass, "schedule-class", "", "schedule class")
	c.Flags().BoolVar(&isControlled, "is-controlled", false, "controlled substance")
	return c
}

func drugsListCmd() *cobra.Command {
	var query string
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List drugs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			resp, err := client.Do(http.MethodGet, cli.WithQuery("/inventory/drugs", v), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory drugs list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by generic name")
	cli.AddPaginationFlags(c, &pg, ": generic_name")
	return c
}

func drugsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get a drug by id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/inventory/drugs/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory drugs get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
