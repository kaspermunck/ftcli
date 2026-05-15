package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var caseCmd = &cobra.Command{
	Use:   "case",
	Short: "Search and inspect parliamentary cases (Sag)",
	Long:  "Search and inspect parliamentary cases — lovforslag, beslutningsforslag, forespørgsler, etc.",
}

var (
	caseSearchYear     int
	caseSearchStatus   string
	caseSearchCategory string
	caseSearchType     string
	caseSearchLimit    int
	caseSearchOrderBy  string
	caseSearchRaw      bool
	caseSearchJSON     bool
)

var caseSearchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search cases by title substring (and optional filters)",
	Long: `Search cases by title substring. Optional filters narrow by year (filing year),
case status text, category text, and case type text. With no query, returns the
latest cases matching the filters.

Examples:
  ftcli case search "klima"
  ftcli case search "klima" --year 2024
  ftcli case search --status "Vedtaget" --limit 20
  ftcli case search --category "Lovforslag" --year 2024`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := ""
		if len(args) == 1 {
			query = args[0]
		}

		var filters []string
		if query != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',titel)", ft.EscapeFilterString(query)))
		}
		if caseSearchYear > 0 {
			start := fmt.Sprintf("%d-01-01T00:00:00", caseSearchYear)
			end := fmt.Sprintf("%d-01-01T00:00:00", caseSearchYear+1)
			filters = append(filters, fmt.Sprintf("opdateringsdato ge datetime'%s' and opdateringsdato lt datetime'%s'", start, end))
		}
		if caseSearchStatus != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Sagsstatus/status)", ft.EscapeFilterString(caseSearchStatus)))
		}
		if caseSearchCategory != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Sagskategori/kategori)", ft.EscapeFilterString(caseSearchCategory)))
		}
		if caseSearchType != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Sagstype/type)", ft.EscapeFilterString(caseSearchType)))
		}

		orderBy := caseSearchOrderBy
		if orderBy == "" {
			orderBy = "opdateringsdato desc"
		}

		q := ft.Query{
			Filter:  joinFilters(filters...),
			Top:     caseSearchLimit,
			OrderBy: orderBy,
			Expand:  "Sagskategori,Sagsstatus,Sagstype,Periode",
		}

		client := ft.NewClient()
		if caseSearchRaw {
			raw, err := client.GetRaw(ft.EntitySag, "", q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}

		var sager []ft.Sag
		if err := client.GetList(ft.EntitySag, q, &sager); err != nil {
			return err
		}
		if Envelope {
			return encodeJSON(ft.Wrap("CaseSearch", sager))
		}
		if caseSearchJSON {
			return encodeJSON(sager)
		}
		printSagList(sager)
		return nil
	},
}

var (
	caseDetailRaw  bool
	caseDetailJSON bool
)

var caseDetailCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show full detail of a single case by ID",
	Long: `Show a single case with its category, status, type, period, steps (Sagstrin),
linked actors, and linked documents expanded inline.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := strconv.Atoi(args[0]); err != nil {
			return fmt.Errorf("case id must be numeric: %s", args[0])
		}

		q := ft.Query{
			Expand: "Sagskategori,Sagsstatus,Sagstype,Periode,Sagstrin,SagAktør/Aktør,SagDokument/Dokument",
		}
		client := ft.NewClient()
		if caseDetailRaw {
			raw, err := client.GetRaw(ft.EntitySag, args[0], q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var sag ft.Sag
		if err := client.GetEntity(ft.EntitySag, args[0], q, &sag); err != nil {
			return err
		}
		if Envelope {
			return encodeJSON(ft.Wrap("Case", sag))
		}
		if caseDetailJSON {
			return encodeJSON(sag)
		}
		printSagDetail(&sag)
		return nil
	},
}

func init() {
	caseSearchCmd.Flags().IntVar(&caseSearchYear, "year", 0, "filter by year (matches opdateringsdato year)")
	caseSearchCmd.Flags().StringVar(&caseSearchStatus, "status", "", "filter by Sagsstatus.status substring (e.g. 'Vedtaget')")
	caseSearchCmd.Flags().StringVar(&caseSearchCategory, "category", "", "filter by Sagskategori.kategori substring (e.g. 'Lovforslag')")
	caseSearchCmd.Flags().StringVar(&caseSearchType, "type", "", "filter by Sagstype.type substring")
	caseSearchCmd.Flags().IntVar(&caseSearchLimit, "limit", 20, "max number of results (max 100)")
	caseSearchCmd.Flags().StringVar(&caseSearchOrderBy, "orderby", "", "OData $orderby clause (default: opdateringsdato desc)")
	caseSearchCmd.Flags().BoolVar(&caseSearchRaw, "raw", false, "print the raw OData response as JSON")
	caseSearchCmd.Flags().BoolVar(&caseSearchJSON, "json", false, "print the parsed result as JSON")

	caseDetailCmd.Flags().BoolVar(&caseDetailRaw, "raw", false, "print the raw OData response as JSON")
	caseDetailCmd.Flags().BoolVar(&caseDetailJSON, "json", false, "print the parsed case as JSON")

	caseCmd.AddCommand(caseSearchCmd, caseDetailCmd)
	rootCmd.AddCommand(caseCmd)
}

func printSagList(sager []ft.Sag) {
	if len(sager) == 0 {
		fmt.Fprintln(os.Stdout, "No matching cases.")
		return
	}
	headers := []string{"ID", "Nummer", "Type", "Status", "Updated", "Title"}
	rows := make([][]string, 0, len(sager))
	for _, s := range sager {
		typeStr := ""
		if s.Sagstype != nil {
			typeStr = s.Sagstype.Type
		}
		status := ""
		if s.Sagsstatus != nil {
			status = s.Sagsstatus.Status
		}
		rows = append(rows, []string{
			strconv.Itoa(s.ID),
			s.Nummer,
			ft.Truncate(typeStr, 18),
			ft.Truncate(status, 22),
			shortDate(s.OpdateringsDato),
			ft.Truncate(s.Titel, 80),
		})
	}
	ft.WriteTable(os.Stdout, headers, rows)
}

func printSagDetail(s *ft.Sag) {
	w := os.Stdout
	fmt.Fprintln(w, "Case")
	fmt.Fprintf(w, "  ID:       %d\n", s.ID)
	if s.Nummer != "" {
		fmt.Fprintf(w, "  Number:   %s\n", s.Nummer)
	}
	if s.Titel != "" {
		fmt.Fprintf(w, "  Title:    %s\n", s.Titel)
	}
	if s.TitelKort != "" && s.TitelKort != s.Titel {
		fmt.Fprintf(w, "  Short:    %s\n", s.TitelKort)
	}
	if s.Sagstype != nil {
		fmt.Fprintf(w, "  Type:     %s\n", s.Sagstype.Type)
	}
	if s.Sagskategori != nil {
		fmt.Fprintf(w, "  Category: %s\n", s.Sagskategori.Kategori)
	}
	if s.Sagsstatus != nil {
		fmt.Fprintf(w, "  Status:   %s\n", s.Sagsstatus.Status)
	}
	if s.Periode != nil {
		fmt.Fprintf(w, "  Period:   %s (%s)\n", s.Periode.Titel, s.Periode.Kode)
	}
	if s.OpdateringsDato != "" {
		fmt.Fprintf(w, "  Updated:  %s\n", shortDate(s.OpdateringsDato))
	}
	if s.AfgoerelsesDato != "" {
		fmt.Fprintf(w, "  Decided:  %s\n", shortDate(s.AfgoerelsesDato))
	}
	if s.Afgoerelse != "" {
		fmt.Fprintf(w, "  Outcome:  %s\n", s.Afgoerelse)
	}
	if s.LovNummer != "" {
		fmt.Fprintf(w, "  Law no.:  %s (%s)\n", s.LovNummer, shortDate(s.LovNummerDato))
	}
	if s.RetsInformationsURL != "" {
		fmt.Fprintf(w, "  Retsinfo: %s\n", s.RetsInformationsURL)
	}

	if s.Resume != "" {
		fmt.Fprintln(w, "\nResumé")
		fmt.Fprintln(w, indent(s.Resume, "  "))
	}
	if s.AfstemningsKonklusion != "" {
		fmt.Fprintln(w, "\nVote conclusion")
		fmt.Fprintln(w, indent(s.AfstemningsKonklusion, "  "))
	}

	if len(s.Sagstrin) > 0 {
		fmt.Fprintln(w, "\nSteps (Sagstrin)")
		for _, st := range s.Sagstrin {
			fmt.Fprintf(w, "  [%d] %s — %s\n", st.ID, shortDate(st.Dato), st.Titel)
		}
	}

	if len(s.SagAktor) > 0 {
		fmt.Fprintln(w, "\nActors (SagAktør)")
		for _, sa := range s.SagAktor {
			name := ""
			typ := ""
			if sa.Aktor != nil {
				name = sa.Aktor.Navn
			}
			if name == "" {
				name = fmt.Sprintf("aktør #%d", sa.AktorID)
			}
			_ = typ
			fmt.Fprintf(w, "  rolleid=%d  %s\n", sa.RolleID, name)
		}
	}

	if len(s.SagDokument) > 0 {
		fmt.Fprintln(w, "\nDocuments (SagDokument)")
		for _, sd := range s.SagDokument {
			title := ""
			if sd.Dokument != nil {
				title = sd.Dokument.Titel
			}
			fmt.Fprintf(w, "  [%d] %s\n", sd.DokumentID, ft.Truncate(title, 100))
		}
	}
}

func indent(s, prefix string) string {
	if s == "" {
		return s
	}
	out := ""
	for i, line := range splitLines(s) {
		if i > 0 {
			out += "\n"
		}
		out += prefix + line
	}
	return out
}

func splitLines(s string) []string {
	out := []string{}
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		if r == '\r' {
			continue
		}
		cur += string(r)
	}
	out = append(out, cur)
	return out
}
