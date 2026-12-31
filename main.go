package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const usage = "Usage: ExposureLens.exe [check | demo | metadata [FILE ...] | help]\nNo argument opens the interactive session. 'check' saves without opening a browser. 'demo' uses synthetic data.\nUse metadata for the offline file picker, or supply up to 20 explicit files for JSON."

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) > 1 && strings.EqualFold(args[0], "metadata") {
		if len(args) > 21 {
			fmt.Fprintln(os.Stderr, usage)
			return 2
		}
		return metadataCLI(args[1:], os.Stdout)
	}
	if len(args) > 1 {
		fmt.Println(usage)
		return 2
	}
	mode := "interactive"
	if len(args) == 1 {
		mode = strings.ToLower(args[0])
		switch mode {
		case "help", "-h", "--help":
			fmt.Println(usage)
			return 0
		case "demo", "check", "metadata":
		default:
			fmt.Println(usage)
			return 2
		}
	}
	interactive := mode == "interactive"
	reader := bufio.NewReader(os.Stdin)
	prompt := func() string {
		s, err := reader.ReadString('\n')
		if err != nil && len(s) == 0 {
			return "q"
		}
		return strings.ToLower(strings.TrimSpace(s))
	}
	stop := func(message string) int {
		fmt.Println(message)
		if interactive {
			fmt.Print("Press Enter to close. ")
			prompt()
		}
		return 2
	}
	fmt.Println("EXPOSURE LENS    /    LOCAL SECURITY REVIEW    /    v" + version)
	if runtime.GOOS != "windows" && mode != "demo" {
		return stop("Live checks require Windows. Use 'demo' for a fictional example.")
	}
	base, err := localBase()
	if err != nil {
		return stop("Cannot locate a fixed local application data folder. No report was written.")
	}
	if mode == "metadata" {
		return openInspector(base)
	}
	if interactive {
		fmt.Println("\nRead-only review of network, protection, update and sharing settings.")
		fmt.Println("No administrator launch needed. The PC check does not inspect your files.")
		fmt.Println("For file metadata, choose M and select files in your browser.")
		fmt.Println("PC reports are saved under %LOCALAPPDATA%\\ExposureLens\\Reports.")
		fmt.Print("\nPress Enter to check this PC, M for file metadata, D for a demo, or Q to exit. ")
		switch prompt() {
		case "":
		case "m":
			if openInspector(base) != 0 {
				return stop("Could not open the file inspector. Open the separate HTML file instead.")
			}
			return 0
		case "d":
			mode = "demo"
		default:
			return 0
		}
	}
	var prev *Report
	for {
		var f Facts
		var partial bool
		if mode == "demo" {
			fmt.Println("\nDEMO ONLY - no security settings were read.")
			f = demoFacts()
		} else {
			fmt.Println("\nReading Windows settings. Allow about 75 seconds for local checks...")
			f, partial = collect()
		}
		report := assessment(f, time.Now(), mode == "demo", partial, prev)
		dir, err := saveReport(base, report)
		if err != nil {
			return stop("Could not complete the report. Check that Local AppData is writable and not redirected.")
		}
		html := filepath.Join(dir, "report.html")
		fmt.Printf("\n%d checks  |  %d action  |  %d review  |  %d unknown  |  %d passed\n", len(report.Checks), report.Counts[priority], report.Counts[review], report.Counts[unknown], report.Counts[clear])
		if report.Partial {
			fmt.Println("Collection was incomplete. Follow the manual verification steps in the report.")
		}
		if prev != nil {
			fmt.Printf("%d status changes since your previous run in this window.\n", report.Changes)
		}
		fmt.Println("Local report saved.")
		if runtime.GOOS == "windows" {
			fmt.Println(filepath.Join("%LOCALAPPDATA%", "ExposureLens", filepath.Base(filepath.Dir(dir)), filepath.Base(dir), "report.html"))
		} else {
			fmt.Println(html)
		}
		code := 0
		if report.Coverage == 0 {
			code = 2
		}
		if !interactive {
			return code
		}
		if !openLocal(html) {
			fmt.Println("Open the report manually using the path above.")
		}
		prev = &report
	menu:
		for {
			if mode == "demo" {
				fmt.Print("\n[O] Open demo   [F] Show files   [Q] Quit   > ")
			} else {
				fmt.Print("\n[R] Recheck PC   [O] Open report   [F] Show files   [Q] Quit   > ")
			}
			switch prompt() {
			case "r":
				if mode != "demo" {
					break menu
				}
			case "o":
				openLocal(html)
			case "f":
				openLocal(dir)
			case "q", "":
				return code
			}
		}
	}
}
