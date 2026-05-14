package cmd

import (
	"fmt"
	"os"

	"github.com/kaspermunck/ftcli/ft"
	"github.com/spf13/cobra"
)

var (
	odataFilter  string
	odataTop     int
	odataSkip    int
	odataOrderBy string
	odataExpand  string
	odataSelect  string
	odataInline  bool
	odataID      string
	odataCount   bool
	odataURL     bool
)

var odataCmd = &cobra.Command{
	Use:   "odata <EntitySet>",
	Short: "Generic OData passthrough for any ODA entity set",
	Long: `Generic OData passthrough — hit any entity set defined in
https://oda.ft.dk/api/$metadata without a dedicated subcommand. Output is
always raw JSON from the API (pretty-printed).

Entity names with Danish characters (Aktør, Møde, MødeAktør, ...) are handled
transparently — type them literally.

Examples:
  ftcli odata Sag --filter "year(opdateringsdato) eq 2024" --top 5
  ftcli odata Aktør --filter "substringof('Mette',navn)" --top 5
  ftcli odata Stemme --filter "afstemningid eq 12345" --expand Aktør,Stemmetype
  ftcli odata Fil --id 4711
  ftcli odata Sag --filter "substringof('klima',titel)" --count
  ftcli odata Møde --top 3 --orderby "dato desc" --url`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		entity := args[0]
		q := ft.Query{
			Filter:      odataFilter,
			Top:         odataTop,
			Skip:        odataSkip,
			OrderBy:     odataOrderBy,
			Expand:      odataExpand,
			Select:      odataSelect,
			InlineCount: odataInline,
		}

		client := ft.NewClient()

		if odataURL {
			fmt.Fprintln(os.Stdout, client.URL(entity, odataID, q))
			return nil
		}

		if odataCount {
			n, err := client.Count(entity, odataFilter)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stdout, "%d\n", n)
			return nil
		}

		raw, err := client.GetRaw(entity, odataID, q)
		if err != nil {
			return err
		}
		return writePrettyJSON(raw)
	},
}

func init() {
	odataCmd.Flags().StringVar(&odataFilter, "filter", "", "OData $filter clause")
	odataCmd.Flags().IntVar(&odataTop, "top", 0, "OData $top (max rows)")
	odataCmd.Flags().IntVar(&odataSkip, "skip", 0, "OData $skip (offset)")
	odataCmd.Flags().StringVar(&odataOrderBy, "orderby", "", "OData $orderby clause")
	odataCmd.Flags().StringVar(&odataExpand, "expand", "", "OData $expand clause (comma-separated navigation properties)")
	odataCmd.Flags().StringVar(&odataSelect, "select", "", "OData $select clause")
	odataCmd.Flags().BoolVar(&odataInline, "inline-count", false, "OData $inlinecount=allpages")
	odataCmd.Flags().StringVar(&odataID, "id", "", "fetch a single entity by id")
	odataCmd.Flags().BoolVar(&odataCount, "count", false, "print only the count of matching rows (uses $inlinecount)")
	odataCmd.Flags().BoolVar(&odataURL, "url", false, "print the built request URL and exit (do not call the API)")
	rootCmd.AddCommand(odataCmd)
}
