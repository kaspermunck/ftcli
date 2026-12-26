package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var actorCmd = &cobra.Command{
	Use:   "actor",
	Short: "Search and inspect actors: MPs, ministers, parties, committees (Aktør)",
	Long: `Actors include MPs (Aktørtype id 5 = Person), ministers, ministries,
parliamentary groups (folketingsgrupper), committees (udvalg), and more.`,
}

var (
	actorSearchType  string
	actorSearchLimit int
	actorSearchRaw   bool
	actorSearchJSON  bool
)

var actorSearchCmd = &cobra.Command{
	Use:   "search [name]",
	Short: "Search actors by name substring",
	Long: `Search actors by name substring. Matches Aktør.navn. Use --type to filter
by Aktørtype.type (e.g. "Person", "Folketingsgruppe", "Udvalg", "Ministertitel").`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := ""
		if len(args) == 1 {
			name = args[0]
		}
		if name == "" && actorSearchType == "" {
			return fmt.Errorf("provide a name to search for, or --type")
		}

		var filters []string
		if name != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',navn)", ft.EscapeFilterString(name)))
		}
		if actorSearchType != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Aktørtype/type)", ft.EscapeFilterString(actorSearchType)))
		}

		q := ft.Query{
			Filter:  joinFilters(filters...),
			Top:     actorSearchLimit,
			OrderBy: "navn asc",
			Expand:  "Aktørtype,Periode",
		}
		client := ft.NewClient()
		if actorSearchRaw {
			raw, err := client.GetRaw(ft.EntityAktor, "", q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var aktorer []ft.Aktor
		if err := client.GetList(ft.EntityAktor, q, &aktorer); err != nil {
			return err
		}
		if Envelope {
			return encodeJSON(ft.Wrap("ActorSearch", aktorer))
		}
		if actorSearchJSON {
			return encodeJSON(aktorer)
		}
		printAktorList(aktorer)
		return nil
	},
}

var (
	actorDetailRaw  bool
	actorDetailJSON bool
)

var actorDetailCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show full detail of one actor by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := strconv.Atoi(args[0]); err != nil {
			return fmt.Errorf("actor id must be numeric: %s", args[0])
		}
		q := ft.Query{Expand: "Aktørtype,Periode"}
		client := ft.NewClient()
		if actorDetailRaw {
			raw, err := client.GetRaw(ft.EntityAktor, args[0], q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var a ft.Aktor
		if err := client.GetEntity(ft.EntityAktor, args[0], q, &a); err != nil {
			return err
		}
		if Envelope {
			return encodeJSON(ft.Wrap("Actor", a))
		}
		if actorDetailJSON {
			return encodeJSON(a)
		}
		printAktorDetail(&a)
		return nil
	},
}

func init() {
	actorSearchCmd.Flags().StringVar(&actorSearchType, "type", "", "filter by Aktørtype.type substring (e.g. Person, Folketingsgruppe, Udvalg)")
	actorSearchCmd.Flags().IntVar(&actorSearchLimit, "limit", 20, "max number of results")
	actorSearchCmd.Flags().BoolVar(&actorSearchRaw, "raw", false, "print the raw OData response as JSON")
	actorSearchCmd.Flags().BoolVar(&actorSearchJSON, "json", false, "print the parsed result as JSON")

	actorDetailCmd.Flags().BoolVar(&actorDetailRaw, "raw", false, "print the raw OData response as JSON")
	actorDetailCmd.Flags().BoolVar(&actorDetailJSON, "json", false, "print the parsed actor as JSON")

	actorCmd.AddCommand(actorSearchCmd, actorDetailCmd)
	rootCmd.AddCommand(actorCmd)
}

func printAktorList(aktorer []ft.Aktor) {
	if len(aktorer) == 0 {
		fmt.Fprintln(os.Stdout, "No matching actors.")
		return
	}
	headers := []string{"ID", "Type", "Group", "Name"}
	rows := make([][]string, 0, len(aktorer))
	for _, a := range aktorer {
		typ := ""
		if a.Aktortype != nil {
			typ = a.Aktortype.Type
		}
		rows = append(rows, []string{
			strconv.Itoa(a.ID),
			ft.Truncate(typ, 22),
			ft.Truncate(a.GruppeNavnKort, 8),
			ft.Truncate(a.Navn, 80),
		})
	}
	ft.WriteTable(os.Stdout, headers, rows)
}

func printAktorDetail(a *ft.Aktor) {
	w := os.Stdout
	fmt.Fprintln(w, "Actor")
	fmt.Fprintf(w, "  ID:        %d\n", a.ID)
	if a.Navn != "" {
		fmt.Fprintf(w, "  Name:      %s\n", a.Navn)
	}
	if a.Fornavn != "" || a.Efternavn != "" {
		fmt.Fprintf(w, "  Person:    %s %s\n", a.Fornavn, a.Efternavn)
	}
	if a.Aktortype != nil {
		fmt.Fprintf(w, "  Type:      %s (id %d)\n", a.Aktortype.Type, a.Aktortype.ID)
	}
	if a.GruppeNavnKort != "" {
		fmt.Fprintf(w, "  Group:     %s\n", a.GruppeNavnKort)
	}
	if a.StartDato != "" {
		fmt.Fprintf(w, "  Start:     %s\n", shortDate(a.StartDato))
	}
	if a.SlutDato != "" {
		fmt.Fprintf(w, "  End:       %s\n", shortDate(a.SlutDato))
	}
	if a.Periode != nil {
		fmt.Fprintf(w, "  Period:    %s (%s)\n", a.Periode.Titel, a.Periode.Kode)
	}
	if a.OpdateringsDato != "" {
		fmt.Fprintf(w, "  Updated:   %s\n", shortDate(a.OpdateringsDato))
	}
	if a.Biografi != "" {
		fmt.Fprintln(w, "\nBiography (raw)")
		fmt.Fprintln(w, indent(a.Biografi, "  "))
	}
}
