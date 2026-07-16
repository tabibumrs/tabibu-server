package concepts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tabibumrs/tabibu-server/cli"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/spf13/cobra"
)

const (
	// gatewayFetchTimeout: the gateway itself can take "150s or more" for
	// 100k+-concept bundles — 5m gives comfortable headroom above that.
	gatewayFetchTimeout   = 5 * time.Minute
	gatewayConfirmTimeout = 30 * time.Second // bundle-applied body is tiny
	seedBatchTimeout      = 120 * time.Second
	defaultSeedBatchSize  = 1000
)

func seedCmd(cfgFn func() *config.Config) *cobra.Command {
	var baseURLFlag, hospitalIDFlag, gatewayAPIKeyFlag string
	var batchSize int

	c := &cobra.Command{
		Use:   "seed",
		Short: "Fetch the concept bundle from the Concept Gateway and seed it into this (or a remote) Tabibu installation",
		Long: `Fetch this hospital's full concept bundle from the Concept Gateway and
apply it to a Tabibu server (local by default, or remote via --server/
--api-key), inserting each of the eleven bundle collections in FK-safe
order (classes/datatypes/reference-sources, then concepts/reference-terms,
then names/descriptions/numerics/answers/sets, then reference-maps last).

Two separate credentials are involved: the Concept Gateway credential
(--base-url/--hospital-id/--gateway-api-key, falling back to tabibu.toml's
concepts section and the TABIBU_CONCEPTS_API_KEY env var) used to fetch
the bundle, and the ordinary --server/--api-key credential used to POST
it into Tabibu — these are never the same key. Reports success or failure
back to the gateway afterward on a best-effort basis; a failure to notify
the gateway is only a warning, not a command failure.`,
		Example: `  tabibu concepts seed
  tabibu concepts seed --batch-size 500
  tabibu concepts seed --base-url https://gateway.example.org --hospital-id H001`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			gwBaseURL, gwHospitalID, gwAPIKey, err := resolveGatewayCreds(cfgFn(), baseURLFlag, hospitalIDFlag, gatewayAPIKeyFlag)
			if err != nil {
				return err
			}
			if batchSize <= 0 {
				batchSize = defaultSeedBatchSize
			}

			// Target Tabibu server (local or remote) — separate credential
			// from the gateway one, resolved the same way every other
			// concepts/admin/etc. command resolves it.
			client, err := cli.ResolveRemoteClient(cmd)
			if err != nil {
				return err
			}

			bundle, err := fetchBundle(cmd, gwBaseURL, gwHospitalID, gwAPIKey)
			if err != nil {
				return err
			}

			seedErr := runSeed(cmd, client, bundle, batchSize)

			if confirmErr := confirmBundleApplied(cmd, gwBaseURL, gwHospitalID, gwAPIKey, bundle.Collections, seedErr); confirmErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to notify gateway of bundle-applied status: %v\n", confirmErr)
			}

			if seedErr != nil {
				return fmt.Errorf("concepts seed: %w", seedErr)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Concept bundle seeded successfully.")
			return nil
		},
	}

	c.Flags().StringVar(&baseURLFlag, "base-url", "", "Concept Gateway base URL (overrides configured value)")
	c.Flags().StringVar(&hospitalIDFlag, "hospital-id", "", "hospital ID for the bundle endpoint (overrides configured value)")
	c.Flags().StringVar(&gatewayAPIKeyFlag, "gateway-api-key", "", "Concept Gateway API key (overrides configured value; distinct from --api-key, which authenticates against the Tabibu server)")
	c.Flags().IntVar(&batchSize, "batch-size", defaultSeedBatchSize, "number of rows per seed request batch")
	return c
}

// resolveGatewayCreds applies flag > cfg.Concepts.X > clear-error precedence.
func resolveGatewayCreds(cfg *config.Config, baseURLFlag, hospitalIDFlag, apiKeyFlag string) (baseURL, hospitalID, apiKey string, err error) {
	baseURL = firstNonEmpty(baseURLFlag, cfg.Concepts.BaseURL)
	hospitalID = firstNonEmpty(hospitalIDFlag, cfg.Concepts.HospitalID)
	apiKey = firstNonEmpty(apiKeyFlag, cfg.Concepts.APIKey)

	var missing []string
	if baseURL == "" {
		missing = append(missing, "base_url")
	}
	if hospitalID == "" {
		missing = append(missing, "hospital_id")
	}
	if apiKey == "" {
		missing = append(missing, "api_key")
	}
	if len(missing) > 0 {
		return "", "", "", fmt.Errorf(
			"concepts seed: missing Concept Gateway configuration (%s) — configure with `tabibu concepts gateway set --base-url ... --hospital-id ...` and the TABIBU_CONCEPTS_API_KEY env var, or override per-run with --base-url/--hospital-id/--gateway-api-key",
			strings.Join(missing, ", "),
		)
	}
	return baseURL, hospitalID, apiKey, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func fetchBundle(cmd *cobra.Command, baseURL, hospitalID, apiKey string) (*models.Bundle, error) {
	url := strings.TrimRight(baseURL, "/") + "/hospitals/" + hospitalID + "/bundle"
	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("concepts seed: build fetch request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	stop := cli.StartSpinner("Fetching concept bundle from gateway...")
	httpClient := &http.Client{Timeout: gatewayFetchTimeout}
	resp, err := httpClient.Do(req)
	stop(err == nil)
	if err != nil {
		return nil, fmt.Errorf("concepts seed: fetch bundle: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("concepts seed: gateway returned %d: %s", resp.StatusCode, string(body))
	}

	var wrapper models.BundleResponse
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("concepts seed: decode bundle response: %w", err)
	}
	return &wrapper.Bundle, nil
}

// runSeed drives every stage in FK-safe order: [classes, datatypes,
// reference_sources] (no deps) -> [concepts, reference_terms] (depend only
// on stage 1) -> [names, descriptions, numerics, answers, sets] (depend
// only on concepts) -> [reference_maps] (depends on concepts AND
// reference_terms).
func runSeed(cmd *cobra.Command, client *cli.APIClient, b *models.Bundle, batchSize int) error {
	steps := []func() error{
		func() error { return seedTable(cmd, client, "concept_classes", "classes", b.ConceptClasses, batchSize) },
		func() error {
			return seedTable(cmd, client, "concept_datatypes", "datatypes", b.ConceptDatatypes, batchSize)
		},
		func() error {
			return seedTable(cmd, client, "concept_reference_sources", "reference-sources", b.ConceptReferenceSources, batchSize)
		},
		func() error { return seedTable(cmd, client, "concepts", "concepts", b.Concepts, batchSize) },
		func() error {
			return seedTable(cmd, client, "concept_reference_terms", "reference-terms", b.ConceptReferenceTerms, batchSize)
		},
		func() error { return seedTable(cmd, client, "concept_names", "names", b.ConceptNames, batchSize) },
		func() error {
			return seedTable(cmd, client, "concept_descriptions", "descriptions", b.ConceptDescriptions, batchSize)
		},
		func() error {
			return seedTable(cmd, client, "concept_numerics", "numerics", b.ConceptNumerics, batchSize)
		},
		func() error { return seedTable(cmd, client, "concept_answers", "answers", b.ConceptAnswers, batchSize) },
		func() error { return seedTable(cmd, client, "concept_sets", "sets", b.ConceptSets, batchSize) },
		func() error {
			return seedTable(cmd, client, "concept_reference_maps", "reference-maps", b.ConceptReferenceMaps, batchSize)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// seedTable POSTs rows to /concepts/seed/<endpoint> in chunks of batchSize,
// updating a per-table cli.StartProgress counter after each chunk.
func seedTable[T any](cmd *cobra.Command, client *cli.APIClient, label, endpoint string, rows []T, batchSize int) error {
	total := len(rows)
	if total == 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "Seeding %s: nothing to do\n", label)
		return nil
	}
	update := cli.StartProgress("Seeding "+label, total)
	for start := 0; start < total; start += batchSize {
		end := start + batchSize
		if end > total {
			end = total
		}
		body := map[string]any{"rows": rows[start:end]}
		resp, err := client.Do(http.MethodPost, "/concepts/seed/"+endpoint, body, cmd.Context(), seedBatchTimeout)
		if err != nil {
			return fmt.Errorf("seed %s (rows %d-%d): %w", label, start, end, err)
		}
		var result struct {
			Upserted int      `json:"upserted"`
			Skipped  []string `json:"skipped"`
		}
		if derr := cli.DecodeJSON(resp, &result); derr != nil {
			resp.Body.Close()
			return fmt.Errorf("seed %s (rows %d-%d): %w", label, start, end, derr)
		}
		resp.Body.Close()
		for _, s := range result.Skipped {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s: skipped %s\n", label, s)
		}
		update(end)
	}
	return nil
}

type bundleAppliedRequest struct {
	Success       bool                      `json:"success"`
	FailureReason string                    `json:"failureReason,omitempty"`
	Collections   []models.BundleCollection `json:"collections"`
}

// confirmBundleApplied always attempts the POST — on seed failure, with
// success:false and the failure reason. Best-effort: the ORIGINAL seeding
// error is what propagates to the user, this is a secondary notification
// and its own failures are only warned, never returned as the command's
// primary error.
func confirmBundleApplied(cmd *cobra.Command, baseURL, hospitalID, apiKey string, collections []models.BundleCollection, seedErr error) error {
	body := bundleAppliedRequest{Success: seedErr == nil, Collections: collections}
	if seedErr != nil {
		body.FailureReason = seedErr.Error()
	}
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal bundle-applied body: %w", err)
	}

	url := strings.TrimRight(baseURL, "/") + "/hospitals/" + hospitalID + "/bundle-applied"
	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("build bundle-applied request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	httpClient := &http.Client{Timeout: gatewayConfirmTimeout}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send bundle-applied: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		rb, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("gateway returned %d: %s", resp.StatusCode, string(rb))
	}
	return nil
}
