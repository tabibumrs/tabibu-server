package inventory

import (
	"fmt"
	"net/http"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func itemsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "items",
		Short: "Manage stock-tracked inventory items",
	}
	cmd.AddCommand(itemsCreateCmd(), itemsListCmd(), itemsGetCmd())
	return cmd
}

func itemsCreateCmd() *cobra.Command {
	var (
		itemName, itemCode, category, unitOfMeasure string
		departmentID                                int
		reorderLevel, initialQuantity               float64
		initialBatchNumber                          string
		drugID                                       string
		genericName, strength, dosageForm           string
		therapeuticClass, scheduleClass             string
		isControlled                                bool
		conceptID                                   int
		drugConceptID                               int
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create an inventory item (drug, supply, or equipment)",
		Long: `Create a stock-tracked inventory item. For --category drug, either
link an existing drug with --drug-id, or omit it and pass the drug fields
(--generic-name etc.) to create the drug in the same request — the
one-swoop path lib/forms/inventory/create-item.tsx also uses.

Interactive by default for whatever flags aren't passed — including the
drug/no-drug branching, which only prompts for the drug fields when
category is drug and no --drug-id was given.`,
		Example: `  tabibu inventory items create
  tabibu inventory items create --item-name Paracetamol --item-code PARA-500 \
    --department-id 1 --category drug --reorder-level 50 \
    --generic-name Paracetamol --strength "500mg" --dosage-form tablet`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("inventory items create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}

			preset := map[string]any{}
			if cmd.Flags().Changed("item-name") {
				preset["item_name"] = itemName
			}
			if cmd.Flags().Changed("item-code") {
				preset["item_code"] = itemCode
			}
			if cmd.Flags().Changed("department-id") {
				preset["department_id"] = departmentID
			}
			if cmd.Flags().Changed("category") {
				preset["category"] = category
			}
			if cmd.Flags().Changed("unit-of-measure") {
				preset["unit_of_measure"] = unitOfMeasure
			}
			if cmd.Flags().Changed("reorder-level") {
				preset["reorder_level"] = reorderLevel
			}
			if cmd.Flags().Changed("initial-quantity") {
				preset["initial_quantity"] = initialQuantity
			}
			if cmd.Flags().Changed("initial-batch-number") {
				preset["initial_batch_number"] = initialBatchNumber
			}
			if cmd.Flags().Changed("drug-id") {
				preset["drug_id"] = drugID
			}
			if cmd.Flags().Changed("concept-id") {
				preset["concept_id"] = conceptID
			}
			if cmd.Flags().Changed("generic-name") {
				preset["drug_generic_name"] = genericName
			}
			if cmd.Flags().Changed("strength") {
				preset["drug_strength"] = strength
			}
			if cmd.Flags().Changed("dosage-form") {
				preset["drug_dosage_form"] = dosageForm
			}
			if cmd.Flags().Changed("therapeutic-class") {
				preset["drug_therapeutic_class"] = therapeuticClass
			}
			if cmd.Flags().Changed("schedule-class") {
				preset["drug_schedule_class"] = scheduleClass
			}
			if cmd.Flags().Changed("is-controlled") {
				preset["drug_is_controlled"] = isControlled
			}
			if cmd.Flags().Changed("drug-concept-id") {
				preset["drug_concept_id"] = drugConceptID
			}

			isDrugCategory := func(v map[string]string) bool { return v["category"] == "drug" }
			isNewDrug := func(v map[string]string) bool { return v["category"] == "drug" && v["drug_id"] == "" }

			fields := []cli.Field{
				{Key: "item_name", Title: "Item name", Kind: cli.FieldString, Required: true},
				{Key: "item_code", Title: "Item code (unique)", Kind: cli.FieldString, Required: true},
				{Key: "department_id", Title: "Department ID", Kind: cli.FieldInt, Required: true},
				{Key: "category", Title: "Category", Kind: cli.FieldSelect, Required: true, Options: categoryOptions},
				{Key: "unit_of_measure", Title: "Unit of measure (e.g. tablet, box)", Kind: cli.FieldString},
				{Key: "reorder_level", Title: "Reorder level", Kind: cli.FieldFloat, Required: true},
				{Key: "initial_quantity", Title: "Initial quantity (optional)", Kind: cli.FieldFloat},
				{Key: "initial_batch_number", Title: "Initial batch number (optional)", Kind: cli.FieldString},
				{Key: "concept_id", Title: "Concept ID (optional)", Kind: cli.FieldInt},
				{Key: "drug_id", Title: "Existing drug ID (leave blank to create a new drug)", Kind: cli.FieldString, ShowIf: isDrugCategory},
				{Key: "drug_generic_name", Title: "New drug: generic name", Kind: cli.FieldString, Required: true, ShowIf: isNewDrug},
				{Key: "drug_strength", Title: "New drug: strength (e.g. 500mg)", Kind: cli.FieldString, ShowIf: isNewDrug},
				{Key: "drug_dosage_form", Title: "New drug: dosage form (e.g. tablet)", Kind: cli.FieldString, ShowIf: isNewDrug},
				{Key: "drug_therapeutic_class", Title: "New drug: therapeutic class", Kind: cli.FieldString, ShowIf: isNewDrug},
				{Key: "drug_schedule_class", Title: "New drug: schedule class", Kind: cli.FieldString, ShowIf: isNewDrug},
				{Key: "drug_is_controlled", Title: "New drug: controlled substance?", Kind: cli.FieldBool, ShowIf: isNewDrug},
				{Key: "drug_concept_id", Title: "New drug: concept ID", Kind: cli.FieldInt, ShowIf: isNewDrug},
			}

			values, err := cli.RunForm(fields, preset)
			if err != nil {
				return err
			}

			// Fold the flat drug_* keys into a nested "drug" object only
			// when actually creating one in the same request — see
			// modules/inventory/models.CreateInventoryItemRequest.Drug. An
			// empty drug_id (explicitly passed as "" to mean "new drug",
			// not "link this uuid") must not survive into the body as a
			// literal "" — the server binds it straight into a *string
			// and Postgres rejects "" as an invalid uuid.
			if values["category"] == "drug" {
				id, _ := values["drug_id"].(string)
				if id == "" {
					delete(values, "drug_id")
					drug := map[string]any{}
					for k, bodyKey := range map[string]string{
						"drug_generic_name":      "generic_name",
						"drug_strength":          "strength",
						"drug_dosage_form":       "dosage_form",
						"drug_therapeutic_class": "therapeutic_class",
						"drug_schedule_class":    "schedule_class",
						"drug_is_controlled":     "is_controlled",
						"drug_concept_id":        "concept_id",
					} {
						if v, ok := values[k]; ok {
							drug[bodyKey] = v
						}
						delete(values, k)
					}
					values["drug"] = drug
				}
			}

			resp, err := client.Do(http.MethodPost, "/inventory/items", values, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory items create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&itemName, "item-name", "", "item name")
	c.Flags().StringVar(&itemCode, "item-code", "", "unique item code")
	c.Flags().IntVar(&departmentID, "department-id", 0, "department id")
	c.Flags().StringVar(&category, "category", "", "category: drug, supply, or equipment")
	c.Flags().StringVar(&unitOfMeasure, "unit-of-measure", "", "unit of measure (e.g. tablet, box)")
	c.Flags().Float64Var(&reorderLevel, "reorder-level", 0, "reorder level")
	c.Flags().Float64Var(&initialQuantity, "initial-quantity", 0, "initial quantity to seed")
	c.Flags().StringVar(&initialBatchNumber, "initial-batch-number", "", "initial batch number")
	c.Flags().IntVar(&conceptID, "concept-id", 0, "concept id (optional)")
	c.Flags().StringVar(&drugID, "drug-id", "", "existing drug id to link (omit to create a new drug)")
	c.Flags().StringVar(&genericName, "generic-name", "", "new drug: generic name")
	c.Flags().StringVar(&strength, "strength", "", "new drug: strength (e.g. 500mg)")
	c.Flags().StringVar(&dosageForm, "dosage-form", "", "new drug: dosage form (e.g. tablet)")
	c.Flags().StringVar(&therapeuticClass, "therapeutic-class", "", "new drug: therapeutic class")
	c.Flags().StringVar(&scheduleClass, "schedule-class", "", "new drug: schedule class")
	c.Flags().BoolVar(&isControlled, "is-controlled", false, "new drug: controlled substance")
	c.Flags().IntVar(&drugConceptID, "drug-concept-id", 0, "new drug: concept id")
	return c
}

var categoryOptions = []huh.Option[string]{
	huh.NewOption("Drug", "drug"),
	huh.NewOption("Supply", "supply"),
	huh.NewOption("Equipment", "equipment"),
}

func itemsListCmd() *cobra.Command {
	var query, category string
	var departmentID int
	var pg cli.PaginationFlags
	c := &cobra.Command{
		Use:   "list",
		Short: "List inventory items",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			v := pg.Values()
			if query != "" {
				v.Set("query", query)
			}
			if category != "" {
				v.Set("category", category)
			}
			if departmentID != 0 {
				v.Set("department_id", fmt.Sprintf("%d", departmentID))
			}
			resp, err := client.Do(http.MethodGet, cli.WithQuery("/inventory/items", v), nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory items list: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&query, "query", "", "search by item name or code")
	c.Flags().StringVar(&category, "category", "", "filter by category: drug, supply, equipment")
	c.Flags().IntVar(&departmentID, "department-id", 0, "filter by department id")
	cli.AddPaginationFlags(c, &pg, ": item_name")
	return c
}

func itemsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get ID",
		Short: "Get an inventory item by id (with batches and recent movements)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			resp, err := client.Do(http.MethodGet, "/inventory/items/"+args[0], nil, cmd.Context())
			if err != nil {
				return fmt.Errorf("inventory items get: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
}
