package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var voteCmd = &cobra.Command{
	Use:   "vote",
	Short: "Voting rounds (Afstemning) and individual MP votes (Stemme)",
	Long: `Voting rounds (Afstemning) group every individual MP vote (Stemme) for a
single division. "ftcli vote get <id>" prints the full roll call.`,
}

var (
	voteListSince     string
	voteListUntil     string
	voteListCase      int
	voteListSagstrin  int
	voteListPassed    string // "yes", "no", "" (any)
	voteListLimit     int
	voteListOrderBy   string
	voteListRaw       bool
	voteListJSON      bool
)

var voteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List voting rounds, newest first",
	Long: `List voting rounds. Filter by date range (the underlying Møde.dato), by case
ID (joins through Sagstrin.sagid), or by Sagstrin id directly.

Examples:
  ftcli vote list --since 2024-01-01
  ftcli vote list --since 2024-09-01 --until 2024-12-31 --limit 50
  ftcli vote list --case 12345
  ftcli vote list --passed yes --since 2024-01-01`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var filters []string
		if voteListSince != "" {
			filters = append(filters, fmt.Sprintf("Møde/dato ge datetime'%sT00:00:00'", voteListSince))
		}
		if voteListUntil != "" {
			filters = append(filters, fmt.Sprintf("Møde/dato le datetime'%sT23:59:59'", voteListUntil))
		}
		if voteListSagstrin > 0 {
			filters = append(filters, fmt.Sprintf("sagstrinid eq %d", voteListSagstrin))
		}
		if voteListCase > 0 {
			filters = append(filters, fmt.Sprintf("Sagstrin/sagid eq %d", voteListCase))
		}
		switch voteListPassed {
		case "":
			// no filter
		case "yes", "true", "1":
			filters = append(filters, "vedtaget eq true")
		case "no", "false", "0":
			filters = append(filters, "vedtaget eq false")
		default:
			return fmt.Errorf("--passed must be yes, no, or empty (got %q)", voteListPassed)
		}

		orderBy := voteListOrderBy
		if orderBy == "" {
			orderBy = "Møde/dato desc,nummer desc"
		}

		q := ft.Query{
			Filter:  joinFilters(filters...),
			Top:     voteListLimit,
			OrderBy: orderBy,
			Expand:  "Møde,Afstemningstype,Sagstrin",
		}
		client := ft.NewClient()
		if voteListRaw {
			raw, err := client.GetRaw(ft.EntityAfstemning, "", q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var afstemninger []ft.Afstemning
		if err := client.GetList(ft.EntityAfstemning, q, &afstemninger); err != nil {
			return err
		}
		if voteListJSON {
			return encodeJSON(afstemninger)
		}
		printAfstemningList(afstemninger)
		return nil
	},
}

var (
	voteDetailRaw  bool
	voteDetailJSON bool
)

var voteDetailCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show a vote round with every individual MP vote (Stemme)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := strconv.Atoi(args[0]); err != nil {
			return fmt.Errorf("vote id must be numeric: %s", args[0])
		}
		q := ft.Query{Expand: "Afstemningstype,Møde,Sagstrin,Stemme/Aktør,Stemme/Stemmetype"}
		client := ft.NewClient()
		if voteDetailRaw {
			raw, err := client.GetRaw(ft.EntityAfstemning, args[0], q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var a ft.Afstemning
		if err := client.GetEntity(ft.EntityAfstemning, args[0], q, &a); err != nil {
			return err
		}
		if voteDetailJSON {
			return encodeJSON(a)
		}
		printAfstemningDetail(&a)
		return nil
	},
}

func init() {
	voteListCmd.Flags().StringVar(&voteListSince, "since", "", "include votes whose Møde.dato is on/after YYYY-MM-DD")
	voteListCmd.Flags().StringVar(&voteListUntil, "until", "", "include votes whose Møde.dato is on/before YYYY-MM-DD")
	voteListCmd.Flags().IntVar(&voteListCase, "case", 0, "filter to votes for a specific Sag.id")
	voteListCmd.Flags().IntVar(&voteListSagstrin, "sagstrin", 0, "filter to votes for a specific Sagstrin.id")
	voteListCmd.Flags().StringVar(&voteListPassed, "passed", "", "filter by outcome: yes|no")
	voteListCmd.Flags().IntVar(&voteListLimit, "limit", 20, "max number of results")
	voteListCmd.Flags().StringVar(&voteListOrderBy, "orderby", "", "OData $orderby clause (default: Møde/dato desc,nummer desc)")
	voteListCmd.Flags().BoolVar(&voteListRaw, "raw", false, "print the raw OData response as JSON")
	voteListCmd.Flags().BoolVar(&voteListJSON, "json", false, "print the parsed result as JSON")

	voteDetailCmd.Flags().BoolVar(&voteDetailRaw, "raw", false, "print the raw OData response as JSON")
	voteDetailCmd.Flags().BoolVar(&voteDetailJSON, "json", false, "print the parsed vote with all Stemme rows as JSON")

	voteCmd.AddCommand(voteListCmd, voteDetailCmd)
	rootCmd.AddCommand(voteCmd)
}

func printAfstemningList(items []ft.Afstemning) {
	if len(items) == 0 {
		fmt.Fprintln(os.Stdout, "No matching votes.")
		return
	}
	headers := []string{"ID", "Nr", "Date", "Type", "Passed", "Conclusion"}
	rows := make([][]string, 0, len(items))
	for _, a := range items {
		date := ""
		if a.Moede != nil {
			date = shortDate(a.Moede.Dato)
		}
		typ := ""
		if a.Afstemningstype != nil {
			typ = a.Afstemningstype.Type
		}
		passed := "no"
		if a.Vedtaget {
			passed = "yes"
		}
		rows = append(rows, []string{
			strconv.Itoa(a.ID),
			strconv.Itoa(a.Nummer),
			date,
			ft.Truncate(typ, 22),
			passed,
			ft.Truncate(ft.FirstLine(a.Konklusion), 80),
		})
	}
	ft.WriteTable(os.Stdout, headers, rows)
}

func printAfstemningDetail(a *ft.Afstemning) {
	w := os.Stdout
	fmt.Fprintln(w, "Vote round (Afstemning)")
	fmt.Fprintf(w, "  ID:       %d\n", a.ID)
	fmt.Fprintf(w, "  Number:   %d\n", a.Nummer)
	if a.Afstemningstype != nil {
		fmt.Fprintf(w, "  Type:     %s\n", a.Afstemningstype.Type)
	}
	if a.Moede != nil {
		fmt.Fprintf(w, "  Meeting:  %s — %s\n", shortDate(a.Moede.Dato), a.Moede.Titel)
	}
	if a.Sagstrin != nil {
		fmt.Fprintf(w, "  Sagstrin: [%d] %s (sagid=%d)\n", a.Sagstrin.ID, a.Sagstrin.Titel, a.Sagstrin.SagID)
	}
	passed := "no"
	if a.Vedtaget {
		passed = "yes"
	}
	fmt.Fprintf(w, "  Passed:   %s\n", passed)
	if a.Konklusion != "" {
		fmt.Fprintln(w, "\nConclusion")
		fmt.Fprintln(w, indent(a.Konklusion, "  "))
	}
	if a.Kommentar != "" {
		fmt.Fprintln(w, "\nComment")
		fmt.Fprintln(w, indent(a.Kommentar, "  "))
	}

	if len(a.Stemme) == 0 {
		return
	}

	// Tally and then full roll call.
	counts := map[string]int{}
	for _, st := range a.Stemme {
		typ := "(unknown)"
		if st.Stemmetype != nil {
			typ = st.Stemmetype.Type
		}
		counts[typ]++
	}
	fmt.Fprintln(w, "\nTally")
	for _, k := range []string{"For", "Imod", "Hverken for eller imod", "Fravær"} {
		if counts[k] > 0 {
			fmt.Fprintf(w, "  %-25s %d\n", k+":", counts[k])
		}
	}
	for k, v := range counts {
		switch k {
		case "For", "Imod", "Hverken for eller imod", "Fravær":
			continue
		}
		fmt.Fprintf(w, "  %-25s %d\n", k+":", v)
	}

	fmt.Fprintln(w, "\nRoll call (Stemme)")
	headers := []string{"AktørID", "Vote", "Name"}
	rows := make([][]string, 0, len(a.Stemme))
	for _, st := range a.Stemme {
		name := ""
		if st.Aktor != nil {
			name = st.Aktor.Navn
		}
		typ := ""
		if st.Stemmetype != nil {
			typ = st.Stemmetype.Type
		}
		rows = append(rows, []string{strconv.Itoa(st.AktorID), typ, name})
	}
	ft.WriteTable(w, headers, rows)
}
