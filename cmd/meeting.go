package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var meetingCmd = &cobra.Command{
	Use:   "meeting",
	Short: "Parliamentary meetings (Møde)",
}

var (
	meetingListSince   string
	meetingListUntil   string
	meetingListType    string
	meetingListTitle   string
	meetingListLimit   int
	meetingListOrderBy string
	meetingListRaw     bool
	meetingListJSON    bool
)

var meetingListCmd = &cobra.Command{
	Use:   "list",
	Short: "List meetings, newest first",
	Long: `List parliamentary meetings. Filter by date range, title substring, or
type substring (Mødetype.type, e.g. "Folketingsmøde", "Udvalgsmøde").

Examples:
  ftcli meeting list --since 2024-09-01
  ftcli meeting list --since 2024-01-01 --type Folketingsmøde --limit 50
  ftcli meeting list --title "klima"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var filters []string
		if meetingListSince != "" {
			filters = append(filters, fmt.Sprintf("dato ge datetime'%sT00:00:00'", meetingListSince))
		}
		if meetingListUntil != "" {
			filters = append(filters, fmt.Sprintf("dato le datetime'%sT23:59:59'", meetingListUntil))
		}
		if meetingListType != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',Mødetype/type)", ft.EscapeFilterString(meetingListType)))
		}
		if meetingListTitle != "" {
			filters = append(filters, fmt.Sprintf("substringof('%s',titel)", ft.EscapeFilterString(meetingListTitle)))
		}

		orderBy := meetingListOrderBy
		if orderBy == "" {
			orderBy = "dato desc"
		}

		q := ft.Query{
			Filter:  joinFilters(filters...),
			Top:     meetingListLimit,
			OrderBy: orderBy,
			Expand:  "Mødetype,Periode",
		}
		client := ft.NewClient()
		if meetingListRaw {
			raw, err := client.GetRaw(ft.EntityMode, "", q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var moder []ft.Mode
		if err := client.GetList(ft.EntityMode, q, &moder); err != nil {
			return err
		}
		if meetingListJSON {
			return encodeJSON(moder)
		}
		printModeList(moder)
		return nil
	},
}

var (
	meetingDetailRaw  bool
	meetingDetailJSON bool
)

var meetingDetailCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show one meeting by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := strconv.Atoi(args[0]); err != nil {
			return fmt.Errorf("meeting id must be numeric: %s", args[0])
		}
		q := ft.Query{Expand: "Mødetype,Periode"}
		client := ft.NewClient()
		if meetingDetailRaw {
			raw, err := client.GetRaw(ft.EntityMode, args[0], q)
			if err != nil {
				return err
			}
			return writePrettyJSON(raw)
		}
		var m ft.Mode
		if err := client.GetEntity(ft.EntityMode, args[0], q, &m); err != nil {
			return err
		}
		if meetingDetailJSON {
			return encodeJSON(m)
		}
		printModeDetail(&m)
		return nil
	},
}

func init() {
	meetingListCmd.Flags().StringVar(&meetingListSince, "since", "", "include meetings on/after YYYY-MM-DD")
	meetingListCmd.Flags().StringVar(&meetingListUntil, "until", "", "include meetings on/before YYYY-MM-DD")
	meetingListCmd.Flags().StringVar(&meetingListType, "type", "", "filter by Mødetype.type substring")
	meetingListCmd.Flags().StringVar(&meetingListTitle, "title", "", "filter by titel substring")
	meetingListCmd.Flags().IntVar(&meetingListLimit, "limit", 20, "max number of results")
	meetingListCmd.Flags().StringVar(&meetingListOrderBy, "orderby", "", "OData $orderby clause (default: dato desc)")
	meetingListCmd.Flags().BoolVar(&meetingListRaw, "raw", false, "print the raw OData response as JSON")
	meetingListCmd.Flags().BoolVar(&meetingListJSON, "json", false, "print the parsed result as JSON")

	meetingDetailCmd.Flags().BoolVar(&meetingDetailRaw, "raw", false, "print the raw OData response as JSON")
	meetingDetailCmd.Flags().BoolVar(&meetingDetailJSON, "json", false, "print the parsed meeting as JSON")

	meetingCmd.AddCommand(meetingListCmd, meetingDetailCmd)
	rootCmd.AddCommand(meetingCmd)
}

func printModeList(items []ft.Mode) {
	if len(items) == 0 {
		fmt.Fprintln(os.Stdout, "No matching meetings.")
		return
	}
	headers := []string{"ID", "Date", "Type", "Title"}
	rows := make([][]string, 0, len(items))
	for _, m := range items {
		typ := ""
		if m.Modetype != nil {
			typ = m.Modetype.Type
		}
		rows = append(rows, []string{
			strconv.Itoa(m.ID),
			shortDate(m.Dato),
			ft.Truncate(typ, 22),
			ft.Truncate(m.Titel, 100),
		})
	}
	ft.WriteTable(os.Stdout, headers, rows)
}

func printModeDetail(m *ft.Mode) {
	w := os.Stdout
	fmt.Fprintln(w, "Meeting")
	fmt.Fprintf(w, "  ID:       %d\n", m.ID)
	if m.Titel != "" {
		fmt.Fprintf(w, "  Title:    %s\n", m.Titel)
	}
	if m.Dato != "" {
		fmt.Fprintf(w, "  Date:     %s\n", shortDate(m.Dato))
	}
	if m.Modetype != nil {
		fmt.Fprintf(w, "  Type:     %s\n", m.Modetype.Type)
	}
	if m.Nummer != "" {
		fmt.Fprintf(w, "  Number:   %s\n", m.Nummer)
	}
	if m.Lokale != "" {
		fmt.Fprintf(w, "  Room:     %s\n", m.Lokale)
	}
	if m.Periode != nil {
		fmt.Fprintf(w, "  Period:   %s (%s)\n", m.Periode.Titel, m.Periode.Kode)
	}
	if m.DagsordenURL != "" {
		fmt.Fprintf(w, "  Agenda:   %s\n", m.DagsordenURL)
	}
	if m.OpdateringsDato != "" {
		fmt.Fprintf(w, "  Updated:  %s\n", shortDate(m.OpdateringsDato))
	}
}
