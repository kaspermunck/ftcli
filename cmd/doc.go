package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var docCmd = &cobra.Command{
	Use:   "doc",
	Short: "Documents (Dokument) and their underlying files (Fil)",
}

var (
	docDetailRaw      bool
	docDetailJSON     bool
	docDetailDownload bool
	docDetailOutDir   string
)

var docDetailCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show a document with its attached files",
	Long: `Show a document by id. Lists every Fil (file variant) with its URL and
format. Pass --download to fetch the file(s) into --out (defaults to .).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := strconv.Atoi(args[0]); err != nil {
			return fmt.Errorf("document id must be numeric: %s", args[0])
		}
		q := ft.Query{Expand: "Fil,Dokumenttype"}
		client := ft.NewClient()
		if docDetailRaw {
			raw, err := client.GetRaw(ft.EntityDokument, args[0], q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var d ft.Dokument
		if err := client.GetEntity(ft.EntityDokument, args[0], q, &d); err != nil {
			return err
		}
		if docDetailJSON {
			return encodeJSON(d)
		}
		printDokumentDetail(&d)

		if docDetailDownload {
			if len(d.Fil) == 0 {
				fmt.Fprintln(os.Stderr, "No files to download.")
				return nil
			}
			outDir := docDetailOutDir
			if outDir == "" {
				outDir = "."
			}
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				return err
			}
			for _, f := range d.Fil {
				if f.FilURL == "" {
					continue
				}
				body, _, err := client.FetchURL(f.FilURL)
				if err != nil {
					fmt.Fprintf(os.Stderr, "skip fil %d: %v\n", f.ID, err)
					continue
				}
				name := defaultFilename(f, d.ID)
				path := filepath.Join(outDir, name)
				if err := os.WriteFile(path, body, 0o644); err != nil {
					return fmt.Errorf("writing %s: %w", path, err)
				}
				fmt.Fprintf(os.Stdout, "Saved: %s (%d bytes)\n", path, len(body))
			}
		}
		return nil
	},
}

var (
	docListSince   string
	docListUntil   string
	docListTitle   string
	docListType    string
	docListCase    int
	docListLimit   int
	docListOrderBy string
	docListRaw     bool
	docListJSON    bool
)

var docListCmd = &cobra.Command{
	Use:   "list",
	Short: "List documents with date/title/type filters",
	Long: `List documents. Filter by date range (Dokument.dato), by title substring,
by Dokumenttype substring, or by case ID (joins through SagDokument).

Examples:
  ftcli doc list --since 2024-09-01 --title "klima"
  ftcli doc list --case 12345
  ftcli doc list --type "Lovforslag"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var filters []string
		if docListSince != "" {
			filters = append(filters, fmt.Sprintf("dato ge datetime'%sT00:00:00'", docListSince))
		}
		if docListUntil != "" {
			filters = append(filters, fmt.Sprintf("dato le datetime'%sT23:59:59'", docListUntil))
		}
		if docListTitle != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',titel)", ft.EscapeFilterString(docListTitle)))
		}
		if docListType != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Dokumenttype/type)", ft.EscapeFilterString(docListType)))
		}
		if docListCase > 0 {
			filters = append(filters, fmt.Sprintf("SagDokument/any(sd: sd/sagid eq %d)", docListCase))
		}

		orderBy := docListOrderBy
		if orderBy == "" {
			orderBy = "dato desc"
		}

		q := ft.Query{
			Filter:  joinFilters(filters...),
			Top:     docListLimit,
			OrderBy: orderBy,
			Expand:  "Dokumenttype",
		}
		client := ft.NewClient()
		if docListRaw {
			raw, err := client.GetRaw(ft.EntityDokument, "", q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var docs []ft.Dokument
		if err := client.GetList(ft.EntityDokument, q, &docs); err != nil {
			return err
		}
		if docListJSON {
			return encodeJSON(docs)
		}
		printDokumentList(docs)
		return nil
	},
}

func init() {
	docDetailCmd.Flags().BoolVar(&docDetailRaw, "raw", false, "print the raw OData response as JSON")
	docDetailCmd.Flags().BoolVar(&docDetailJSON, "json", false, "print the parsed document as JSON")
	docDetailCmd.Flags().BoolVar(&docDetailDownload, "download", false, "download each Fil into --out")
	docDetailCmd.Flags().StringVar(&docDetailOutDir, "out", ".", "directory to write downloaded files into")

	docListCmd.Flags().StringVar(&docListSince, "since", "", "Dokument.dato on/after YYYY-MM-DD")
	docListCmd.Flags().StringVar(&docListUntil, "until", "", "Dokument.dato on/before YYYY-MM-DD")
	docListCmd.Flags().StringVar(&docListTitle, "title", "", "filter by titel substring")
	docListCmd.Flags().StringVar(&docListType, "type", "", "filter by Dokumenttype.type substring")
	docListCmd.Flags().IntVar(&docListCase, "case", 0, "filter to documents linked to a specific Sag.id")
	docListCmd.Flags().IntVar(&docListLimit, "limit", 20, "max number of results")
	docListCmd.Flags().StringVar(&docListOrderBy, "orderby", "", "OData $orderby clause (default: dato desc)")
	docListCmd.Flags().BoolVar(&docListRaw, "raw", false, "print the raw OData response as JSON")
	docListCmd.Flags().BoolVar(&docListJSON, "json", false, "print the parsed result as JSON")

	docCmd.AddCommand(docDetailCmd, docListCmd)
	rootCmd.AddCommand(docCmd)
}

func printDokumentList(docs []ft.Dokument) {
	if len(docs) == 0 {
		fmt.Fprintln(os.Stdout, "No matching documents.")
		return
	}
	headers := []string{"ID", "Date", "Type", "Title"}
	rows := make([][]string, 0, len(docs))
	for _, d := range docs {
		typ := ""
		if d.Dokumenttype != nil {
			typ = d.Dokumenttype.Type
		}
		rows = append(rows, []string{
			strconv.Itoa(d.ID),
			shortDate(d.Dato),
			ft.Truncate(typ, 22),
			ft.Truncate(d.Titel, 100),
		})
	}
	ft.WriteTable(os.Stdout, headers, rows)
}

func printDokumentDetail(d *ft.Dokument) {
	w := os.Stdout
	fmt.Fprintln(w, "Document")
	fmt.Fprintf(w, "  ID:       %d\n", d.ID)
	if d.Titel != "" {
		fmt.Fprintf(w, "  Title:    %s\n", d.Titel)
	}
	if d.Dokumenttype != nil {
		fmt.Fprintf(w, "  Type:     %s\n", d.Dokumenttype.Type)
	}
	if d.Dato != "" {
		fmt.Fprintf(w, "  Date:     %s\n", shortDate(d.Dato))
	}
	if d.ModtagelsesDato != "" {
		fmt.Fprintf(w, "  Received: %s\n", shortDate(d.ModtagelsesDato))
	}
	if d.FrigivelsesDato != "" {
		fmt.Fprintf(w, "  Released: %s\n", shortDate(d.FrigivelsesDato))
	}
	if d.OpdateringsDato != "" {
		fmt.Fprintf(w, "  Updated:  %s\n", shortDate(d.OpdateringsDato))
	}

	if len(d.Fil) == 0 {
		fmt.Fprintln(w, "\nNo files attached.")
		return
	}
	fmt.Fprintln(w, "\nFiles (Fil)")
	headers := []string{"ID", "Format", "Variant", "Title", "URL"}
	rows := make([][]string, 0, len(d.Fil))
	for _, f := range d.Fil {
		rows = append(rows, []string{
			strconv.Itoa(f.ID),
			f.Format,
			f.VariantKode,
			ft.Truncate(f.Titel, 40),
			f.FilURL,
		})
	}
	ft.WriteTable(w, headers, rows)
}

// defaultFilename builds a sensible filename for a downloaded Fil. Prefers the
// last path segment of FilURL; falls back to "<docid>-<filid>.<format>".
func defaultFilename(f ft.Fil, docID int) string {
	if f.FilURL != "" {
		// Take whatever's after the last slash.
		parts := strings.Split(f.FilURL, "/")
		last := parts[len(parts)-1]
		// Strip query string.
		if i := strings.Index(last, "?"); i >= 0 {
			last = last[:i]
		}
		if last != "" {
			return last
		}
	}
	ext := strings.ToLower(f.Format)
	if ext == "" {
		ext = "bin"
	}
	return fmt.Sprintf("%d-%d.%s", docID, f.ID, ext)
}
