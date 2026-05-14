package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ftcli",
	Short: "CLI for querying Folketingets Open Data API (oda.ft.dk)",
	Long: `ftcli queries Folketingets Open Data API (https://oda.ft.dk/api/).

Commands:
  case      Search and inspect parliamentary cases (Sag)
  actor     Search and inspect actors: MPs, ministers, parties, committees (Aktør)
  vote      Voting rounds (Afstemning) and individual MP votes (Stemme)
  meeting   Parliamentary meetings (Møde)
  doc       Documents (Dokument) and their files (Fil)
  odata     Generic OData passthrough for any entity set

No authentication required. The API is fully public.`,
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
