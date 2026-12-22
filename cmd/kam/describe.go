package main

import (
	"fmt"
	"io"
	"slices"
	"text/tabwriter"

	"github.com/gin-gonic/gin"
	"kam/internal/app"
	"kam/internal/core"
	"kam/internal/integrations/all"
)

func printRoutes(out io.Writer) {
	gin.SetMode(gin.ReleaseMode)
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "METHOD\tPATH\tAREA\tHANDLER")
	for _, route := range core.Describe().Routes {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", route.Method, route.Path, route.Tag, route.Handler)
	}
	table.Flush()
}

// printOpenAPI writes the description of the API that the server gives at /api/v1/openapi.json. The web app's client
// is generated from it.
func printOpenAPI(out io.Writer) error {
	gin.SetMode(gin.ReleaseMode)
	text, err := core.Describe().Text()
	if err != nil {
		return err
	}
	_, err = out.Write(text)
	return err
}

func printJobs(out io.Writer) {
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "JOB\tFIRST\tEVERY")
	all.MustRegister()
	for _, entry := range slices.Concat(app.Schedule, app.Plugged()) {
		fmt.Fprintf(table, "%s\t%s\t%s\n", entry.Name, entry.First, entry.Every)
	}
	table.Flush()
}
