package orders

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/tabibumrs/tabibu-server/cli"
)

func ordersCreateCmd() *cobra.Command {
	var (
		patientID, encounterID              string
		departmentID, stationID, conceptID  int
		careSetting, priority, instructions string
		hasOrderable, isDrugOrder           bool
		orderableID                         string
		drugID, drugNonCoded, frequency     string
		dosingInstructions                  string
		dose, quantity                      float64
		duration                            int
		asNeeded                            bool
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create an order",
		Long: `Create an order. Patient and encounter can be looked up
interactively (search by patient name, then pick from their encounters) —
useful since an order needs a real encounter_id, not just a patient_id.`,
		Example: `  tabibu orders create
  tabibu orders create --department-id 1 --orderable-id 5`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}
			if client.APIKey == "" {
				return fmt.Errorf("orders create requires an API key — use --api-key or configure in ~/.tabibu-cli.toml")
			}

			preset := map[string]any{}
			setIf := func(flag, key string, v any) {
				if cmd.Flags().Changed(flag) {
					preset[key] = v
				}
			}
			setIf("patient-id", "patient_id", patientID)
			setIf("encounter-id", "encounter_id", encounterID)
			setIf("department-id", "department_id", departmentID)
			setIf("concept-id", "concept_id", conceptID)
			setIf("station-id", "station_id", stationID)
			setIf("care-setting", "care_setting", careSetting)
			setIf("priority", "priority", priority)
			setIf("instructions", "instructions", instructions)
			setIf("has-orderable", "has_orderable", hasOrderable)
			setIf("orderable-id", "orderable_id", orderableID)
			setIf("is-drug-order", "is_drug_order", isDrugOrder)
			setIf("drug-id", "drug_id", drugID)
			setIf("drug-non-coded", "drug_non_coded", drugNonCoded)
			setIf("dose", "dose", dose)
			setIf("frequency", "frequency", frequency)
			setIf("duration", "duration", duration)
			setIf("quantity", "quantity", quantity)
			setIf("as-needed", "as_needed", asNeeded)
			setIf("dosing-instructions", "dosing_instructions", dosingInstructions)

			wantsOrderable := func(v map[string]string) bool { return v["has_orderable"] == "true" }
			wantsDrug := func(v map[string]string) bool { return v["is_drug_order"] == "true" }

			fields := []cli.Field{
				{
					Key: "patient_id", Title: "Patient (search by name)", Kind: cli.FieldSearch,
					Search: cli.SearchAPI(client, cmd.Context(), "/patients/", "query", func(row map[string]any) string {
						return fmt.Sprintf("%v %v (id %v)", row["given_name"], row["family_name"], row["id"])
					}),
				},
				{
					Key: "encounter_id", Title: "Encounter (that patient's encounters, most recent first)", Kind: cli.FieldSearch,
					Search: searchEncountersForPatient(client, cmd.Context()),
				},
				{Key: "department_id", Title: "Department ID", Kind: cli.FieldInt, Required: true},
				{Key: "concept_id", Title: "Concept ID", Kind: cli.FieldInt, Required: true},
				{Key: "station_id", Title: "Station ID (optional)", Kind: cli.FieldInt},
				{Key: "care_setting", Title: "Care setting (optional, e.g. outpatient/inpatient — blank uses the server default)", Kind: cli.FieldString},
				{Key: "priority", Title: "Priority (optional — blank uses the server default)", Kind: cli.FieldString},
				{Key: "instructions", Title: "Instructions (optional)", Kind: cli.FieldString},
				{Key: "has_orderable", Title: "Order a catalog item (orderable)?", Kind: cli.FieldBool},
				{
					Key: "orderable_id", Title: "Orderable (search by code)", Kind: cli.FieldSearch, ShowIf: wantsOrderable,
					Search: cli.SearchAPI(client, cmd.Context(), "/inventory/orderables", "query", func(row map[string]any) string {
						return fmt.Sprintf("%v — price %v (id %v)", row["code"], row["price"], row["id"])
					}),
				},
				{Key: "is_drug_order", Title: "Is this also a drug order?", Kind: cli.FieldBool},
				{
					Key: "drug_id", Title: "Drug (search by generic name — leave blank for a non-coded drug)", Kind: cli.FieldSearch, ShowIf: wantsDrug,
					Search: cli.SearchAPI(client, cmd.Context(), "/inventory/drugs", "query", func(row map[string]any) string {
						return fmt.Sprintf("%v (id %v)", row["generic_name"], row["id"])
					}),
				},
				{Key: "drug_non_coded", Title: "Non-coded drug name (only if no drug picked above)", Kind: cli.FieldString, ShowIf: wantsDrug},
				{Key: "dose", Title: "Dose", Kind: cli.FieldFloat, ShowIf: wantsDrug},
				{Key: "frequency", Title: "Frequency (e.g. 'twice daily')", Kind: cli.FieldString, ShowIf: wantsDrug},
				{Key: "duration", Title: "Duration (days)", Kind: cli.FieldInt, ShowIf: wantsDrug},
				{Key: "quantity", Title: "Quantity to dispense", Kind: cli.FieldFloat, ShowIf: wantsDrug},
				{Key: "as_needed", Title: "As needed (PRN)?", Kind: cli.FieldBool, ShowIf: wantsDrug},
				{Key: "dosing_instructions", Title: "Dosing instructions (optional)", Kind: cli.FieldString, ShowIf: wantsDrug},
			}

			values, err := cli.RunForm(fields, preset)
			if err != nil {
				return err
			}

			body, err := buildCreateOrderBody(values)
			if err != nil {
				return err
			}

			resp, err := client.Do(http.MethodPost, "/orders/", body, cmd.Context())
			if err != nil {
				return fmt.Errorf("orders create: %w", err)
			}
			defer resp.Body.Close()
			return cli.PrintJSON(cmd, resp)
		},
	}
	c.Flags().StringVar(&patientID, "patient-id", "", "patient id")
	c.Flags().StringVar(&encounterID, "encounter-id", "", "encounter id")
	c.Flags().IntVar(&departmentID, "department-id", 0, "department id")
	c.Flags().IntVar(&conceptID, "concept-id", 0, "concept id")
	c.Flags().IntVar(&stationID, "station-id", 0, "station id (optional)")
	c.Flags().StringVar(&careSetting, "care-setting", "", "care setting (optional)")
	c.Flags().StringVar(&priority, "priority", "", "priority (optional)")
	c.Flags().StringVar(&instructions, "instructions", "", "instructions (optional)")
	c.Flags().BoolVar(&hasOrderable, "has-orderable", false, "order a catalog item (orderable)")
	c.Flags().StringVar(&orderableID, "orderable-id", "", "orderable id")
	c.Flags().BoolVar(&isDrugOrder, "is-drug-order", false, "is this also a drug order")
	c.Flags().StringVar(&drugID, "drug-id", "", "drug id")
	c.Flags().StringVar(&drugNonCoded, "drug-non-coded", "", "non-coded drug name (if no drug-id)")
	c.Flags().Float64Var(&dose, "dose", 0, "dose")
	c.Flags().StringVar(&frequency, "frequency", "", "frequency (e.g. 'twice daily')")
	c.Flags().IntVar(&duration, "duration", 0, "duration (days)")
	c.Flags().Float64Var(&quantity, "quantity", 0, "quantity to dispense")
	c.Flags().BoolVar(&asNeeded, "as-needed", false, "as needed (PRN)")
	c.Flags().StringVar(&dosingInstructions, "dosing-instructions", "", "dosing instructions")
	return c
}

// searchEncountersForPatient scopes the encounter picker to whatever
// patient_id an earlier field in the same form already resolved —
// encounters have no free-text search of their own (unlike
// patients/drugs/orderables), so the typed query is ignored and every
// encounter for that patient is listed instead, most recent first, so the
// user can pick the open one themselves.
func searchEncountersForPatient(client *cli.APIClient, ctx context.Context) func(query string, values map[string]string) ([]cli.SearchOption, error) {
	return func(_ string, values map[string]string) ([]cli.SearchOption, error) {
		patientID := values["patient_id"]
		if patientID == "" {
			return nil, fmt.Errorf("pick a patient first")
		}
		v := url.Values{}
		v.Set("patient_id", patientID)
		v.Set("sort", "encounter_datetime")
		v.Set("order", "desc")
		v.Set("per_page", "20")
		resp, err := client.Do(http.MethodGet, cli.WithQuery("/encounters/", v), nil, ctx)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var page struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
			return nil, fmt.Errorf("cli: search encounters: decode response: %w", err)
		}
		opts := make([]cli.SearchOption, 0, len(page.Data))
		for _, row := range page.Data {
			opts = append(opts, cli.SearchOption{
				Label: fmt.Sprintf("#%v — %v (%v)", row["id"], row["encounter_datetime"], row["status"]),
				Value: fmt.Sprintf("%v", row["id"]),
			})
		}
		return opts, nil
	}
}

// buildCreateOrderBody converts RunForm's flat map into the nested
// CreateOrderRequest shape — encounter_id/orderable_id come back as
// strings from FieldSearch (every search result's Value is a string) but
// the server expects numbers, and has_orderable/is_drug_order are local
// toggles only, never real request fields.
func buildCreateOrderBody(values map[string]any) (map[string]any, error) {
	body := map[string]any{}
	for k, v := range values {
		body[k] = v
	}

	hasOrderable, _ := body["has_orderable"].(bool)
	isDrugOrder, _ := body["is_drug_order"].(bool)
	delete(body, "has_orderable")
	delete(body, "is_drug_order")

	if err := toInt(body, "encounter_id"); err != nil {
		return nil, err
	}
	if !hasOrderable {
		delete(body, "orderable_id")
	} else if err := toInt(body, "orderable_id"); err != nil {
		return nil, err
	}

	if !isDrugOrder {
		for _, k := range []string{"drug_id", "drug_non_coded", "dose", "frequency", "duration", "quantity", "as_needed", "dosing_instructions"} {
			delete(body, k)
		}
		return body, nil
	}

	drugOrder := map[string]any{}
	for _, k := range []string{"drug_id", "drug_non_coded", "dose", "frequency", "duration", "quantity", "as_needed", "dosing_instructions"} {
		if v, ok := body[k]; ok {
			drugOrder[k] = v
			delete(body, k)
		}
	}
	body["drug_order"] = drugOrder
	return body, nil
}

func toInt(body map[string]any, key string) error {
	v, ok := body[key]
	if !ok {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil // already a number (e.g. came from --flag as an int)
	}
	if s == "" {
		delete(body, key)
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("orders create: %s must be an integer: %w", key, err)
	}
	body[key] = n
	return nil
}
