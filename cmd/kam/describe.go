package main

import (
	"fmt"
	"io"
	"slices"
	"text/tabwriter"

	"kam/internal/app"
	"kam/internal/core"
	"kam/internal/integrations/all"
	"github.com/gin-gonic/gin"
)

// printRoutes lists every address with its area and handler, in the order they are registered.
func printRoutes(out io.Writer) {
	gin.SetMode(gin.ReleaseMode)
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "METHOD\tPATH\tAREA\tHANDLER")
	for _, route := range core.Describe().Routes {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", route.Method, route.Path, route.Tag, route.Handler)
	}
	table.Flush()
}

// printJobs lists the background work, when each first runs after the start and how often after that.
func printJobs(out io.Writer) {
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "JOB\tFIRST\tEVERY")
	all.MustRegister()
	for _, entry := range slices.Concat(app.Schedule, app.Plugged()) {
		fmt.Fprintf(table, "%s\t%s\t%s\n", entry.Name, entry.First, entry.Every)
	}
	table.Flush()
}
