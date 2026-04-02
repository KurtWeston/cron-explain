package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/yourusername/cron-explain/pkg/explainer"
	"github.com/yourusername/cron-explain/pkg/parser"
	"github.com/yourusername/cron-explain/pkg/scheduler"
)

var (
	nextCount int
	jsonOutput bool
	verbose bool
)

type JSONOutput struct {
	Expression  string   `json:"expression"`
	Description string   `json:"description"`
	NextRuns    []string `json:"next_runs"`
	Fields      *parser.CronFields `json:"fields,omitempty"`
}

var rootCmd = &cobra.Command{
	Use:   "cron-explain [cron-expression]",
	Short: "Parse cron expressions into human-readable descriptions",
	Long:  "Parse cron expressions, convert to natural language, and calculate next execution times.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runExplain,
}

func init() {
	rootCmd.Flags().IntVarP(&nextCount, "next", "n", 5, "number of next execution times to show (1-100)")
	rootCmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "output in JSON format")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show detailed field breakdown")
}

func runExplain(cmd *cobra.Command, args []string) error {
	var cronExpr string

	if len(args) > 0 {
		cronExpr = args[0]
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			cronExpr = strings.TrimSpace(scanner.Text())
		}
		if cronExpr == "" {
			return fmt.Errorf("no cron expression provided")
		}
	}

	if nextCount < 1 || nextCount > 100 {
		return fmt.Errorf("--next must be between 1 and 100")
	}

	fields, err := parser.Parse(cronExpr)
	if err != nil {
		if !jsonOutput {
			color.Red("Error: %v", err)
		}
		return err
	}

	description := explainer.Explain(fields)
	nextRuns, err := scheduler.NextExecutions(fields, nextCount)
	if err != nil {
		return err
	}

	if jsonOutput {
		output := JSONOutput{
			Expression:  cronExpr,
			Description: description,
			NextRuns:    formatTimes(nextRuns),
		}
		if verbose {
			output.Fields = fields
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(output)
	}

	color.Cyan("Cron Expression: %s", cronExpr)
	color.Green("\nDescription: %s", description)

	if verbose {
		printVerbose(fields)
	}

	color.Yellow("\nNext %d executions:", nextCount)
	for i, t := range nextRuns {
		fmt.Printf("  %d. %s\n", i+1, t.Format("2006-01-02 15:04:05 MST"))
	}

	return nil
}

func printVerbose(fields *parser.CronFields) {
	color.Magenta("\nField Breakdown:")
	if fields.Second != "" {
		fmt.Printf("  Second:  %s\n", fields.Second)
	}
	fmt.Printf("  Minute:  %s\n", fields.Minute)
	fmt.Printf("  Hour:    %s\n", fields.Hour)
	fmt.Printf("  Day:     %s\n", fields.Day)
	fmt.Printf("  Month:   %s\n", fields.Month)
	fmt.Printf("  Weekday: %s\n", fields.Weekday)
	if fields.Year != "" {
		fmt.Printf("  Year:    %s\n", fields.Year)
	}
}

func formatTimes(times []interface{}) []string {
	result := make([]string, len(times))
	for i, t := range times {
		result[i] = t.(string)
	}
	return result
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
