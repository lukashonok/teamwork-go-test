package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

var Flags = []cli.Flag{
	&cli.StringFlag{
		Name:     "inputFile",
		Aliases:  []string{"i"},
		Usage:    "Path to input CSV file",
		Required: true,
		Validator: func(s string) error {
			if _, err := os.Stat(s); errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("provided inputFile does not exists")
			}
			return nil
		},
	},
	&cli.StringFlag{
		Name:    "outputFile",
		Aliases: []string{"o"},
		Value:   defaultOutputFile(),
		Usage:   "Path to output file (default: ./output.csv). If file is empty, console will be used as output!",
	},
	&cli.StringFlag{
		Name:  "logFile",
		Usage: "Path to log file (default: ./logs/<datetime>.log)",
		Value: defaultLogFile(),
	},
	&cli.StringFlag{
		Name:    "sort",
		Aliases: []string{"s"},
		Usage:   "Sorting direction: +/-. Sorting Value: name|count. Example: -name|+count",
		Value:   "-name",
		Validator: func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("empty sort provided")
			}
			directions := map[byte]bool{'-': true, '+': true}
			if _, ok := directions[s[0]]; !ok {
				return fmt.Errorf("invalid sorting direction provided")
			}
			values := map[string]bool{"name": true, "count": true}
			if _, ok := values[s[1:]]; !ok {
				return fmt.Errorf("invalid sorting direction provided")
			}
			return nil
		},
	},
	&cli.StringFlag{
		Name:    "extension-from",
		Aliases: []string{"f"},
		Usage:   "File extension (available: csv, json)",
		Value:   "csv",
		Validator: func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("empty extension provided")
			}
			extensions := map[string]bool{"csv": true, "json": true}
			if _, ok := extensions[s]; !ok {
				return fmt.Errorf("invalid extension provided, possible values: csv, json")
			}
			return nil
		},
	},
	&cli.StringFlag{
		Name:    "extension-to",
		Aliases: []string{"t"},
		Usage:   "File extension (available: csv, json)",
		Value:   "csv",
		Validator: func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("empty extension provided")
			}
			extensions := map[string]bool{"csv": true, "json": true}
			if _, ok := extensions[s]; !ok {
				return fmt.Errorf("invalid extension provided, possible values: csv, json")
			}
			return nil
		},
	},
	&cli.StringFlag{
		Name:    "mode",
		Aliases: []string{"m"},
		Usage:   "File extension (available: domain)",
		Value:   "domain",
		Validator: func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("empty mode provided")
			}
			extensions := map[string]bool{"domain": true}
			if _, ok := extensions[s]; !ok {
				return fmt.Errorf("invalid mode provided, possible values: domain")
			}
			return nil
		},
	},
}
