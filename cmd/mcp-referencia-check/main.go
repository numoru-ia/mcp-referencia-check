// Command mcp-referencia-check lists the MCP reference servers launched by MCP
// client configuration files and flags the ones pinned below the lowest fixed
// version. It reads files only: it never runs the configured servers and makes
// no network calls.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/numoru-ia/mcp-referencia-check/internal/catalog"
	"github.com/numoru-ia/mcp-referencia-check/internal/scan"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mcp-referencia-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	ci := fs.Bool("ci", false, "exit 2 when a server is vulnerable or date-versioned")
	md := fs.Bool("md", false, "print a Markdown table instead of plain text")
	list := fs.Bool("catalog", false, "print the catalog of minimum fixed versions and exit")
	var installed multi
	fs.Var(&installed, "installed", "package=version actually installed, used when the config does not pin one (repeatable)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: mcp-referencia-check [-ci] [-md] [-installed pkg=ver ...] config.json ...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *list {
		printCatalog(stdout)
		return 0
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 1
	}
	inst := map[string]string{}
	for _, kv := range installed {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" || v == "" {
			fmt.Fprintf(stderr, "bad -installed %q: want package=version\n", kv)
			return 1
		}
		inst[k] = v
	}

	var all []scan.Finding
	for _, path := range fs.Args() {
		fnd, err := scan.File(path, inst)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		all = append(all, fnd...)
	}

	if *md {
		fmt.Fprintln(stdout, "| File | Server | Package | Version | Min fixed | Status | Detail |")
		fmt.Fprintln(stdout, "|---|---|---|---|---|---|---|")
		for _, f := range all {
			fmt.Fprintf(stdout, "| %s | %s | `%s` | %s | %s | **%s** | %s |\n",
				f.File, f.Server, f.Package, dash(f.Version), dash(f.MinFixed), f.Status, f.Detail)
		}
	} else {
		tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "FILE\tSERVER\tPACKAGE\tVERSION\tMIN FIXED\tSTATUS\tDETAIL")
		for _, f := range all {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				f.File, f.Server, f.Package, dash(f.Version), dash(f.MinFixed), f.Status, f.Detail)
		}
		tw.Flush()
	}

	failing := 0
	for _, f := range all {
		if f.Status.Failing() {
			failing++
		}
	}
	fmt.Fprintf(stdout, "\n%d reference server(s) found, %d below the fixed version (catalog %s).\n",
		len(all), failing, catalog.Snapshot)
	if *ci && failing > 0 {
		return 2
	}
	return 0
}

func printCatalog(w io.Writer) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PACKAGE\tREGISTRY\tMIN FIXED\tSOURCE")
	for _, p := range catalog.Packages {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.Name, p.Ecosystem, dash(p.MinFixed), p.Source)
	}
	tw.Flush()
	fmt.Fprintf(w, "\nSnapshot %s. Newer advisories: https://github.com/modelcontextprotocol/servers/security/advisories\n", catalog.Snapshot)
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
