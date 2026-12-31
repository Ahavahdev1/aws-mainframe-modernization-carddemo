// Compares the files written by the Go programs with the files written by the original COBOL programs.
//
//	cd modernized-go && go run ./reference
//
// Exit code 0: every file has the same content. Exit code 1: at least one file differs.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type span struct{ from, to int } // columns, first = 1

type check struct {
	name       string
	cobol, got string
	length     int    // record length
	skip       []span // columns that are not compared: run time stamps, FILLER
	keyed      bool   // indexed file: the order of the records is that of the key
	binary     bool   // compare every byte; otherwise X'00' (storage COBOL never filled) equals a space
}

var failed int

func main() {
	if _, err := os.Stat("reference/cobol"); err != nil {
		fmt.Println("run it in modernized-go: go run ./reference")
		os.Exit(2)
	}
	tmp, err := os.MkdirTemp("", "carddemo-")
	if err != nil {
		panic(err)
	}
	defer func() {
		if failed == 0 {
			os.RemoveAll(tmp)
		} else {
			fmt.Printf("\n%d checks failed. Files of this run: %s\n", failed, tmp)
			os.Exit(1)
		}
	}()
	data, _ := filepath.Abs("../app/data/ASCII")
	in, _ := filepath.Abs("reference/in")
	d := func(n string) string { return filepath.Join(data, n) }
	i := func(n string) string { return filepath.Join(in, n) }
	o := func(n string) string { return filepath.Join(tmp, n) }

	run("cbtrn02c.go", 4, map[string]string{
		"COBOL_DD_ACCTFILE": d("acctdata.txt"), "COBOL_DD_DALYTRAN": d("dailytran.txt"),
		"COBOL_DD_XREFFILE": d("cardxref.txt"), "COBOL_DD_TCATBALF": d("tcatbal.txt"),
		"COBOL_OUT_ACCTFILE": o("ACCT1"), "COBOL_OUT_TCATBALF": o("TCAT1"),
		"COBOL_OUT_TRANFILE": o("TRAN1"), "COBOL_OUT_DALYREJS": o("REJS")})
	stamps := []span{{305, 330}}
	compare(check{"CBTRN02C accounts", "post_ACCTFILE.txt", o("ACCT1"), 300, nil, false, false})
	compare(check{"CBTRN02C transactions", "post_TRANFILE.txt", o("TRAN1"), 350, stamps, false, false})
	compare(check{"CBTRN02C category balances", "post_TCATBALF.txt", o("TCAT1"), 50, []span{{29, 50}}, true, false})
	compare(check{"CBTRN02C rejects", "DALYREJS.txt", o("REJS"), 430, nil, false, false})

	run("cbact04c.go", 0, map[string]string{
		"COBOL_DD_TCATBALF": o("TCAT1"), "COBOL_DD_XREFFILE": d("cardxref.txt"),
		"COBOL_DD_ACCTFILE": o("ACCT1"), "COBOL_DD_DISCGRP": d("discgrp.txt"),
		"COBOL_OUT_ACCTFILE": o("ACCT2"), "COBOL_OUT_TRANSACT": o("INTR")}, "2022071800")
	compare(check{"CBACT04C accounts", "int-chained_ACCTFILE.txt", o("ACCT2"), 300, nil, false, false})
	compare(check{"CBACT04C interest", "int-chained_TRANSACT.txt", o("INTR"), 350, []span{{279, 330}}, false, false})

	run("cbtrn03c.go", 0, map[string]string{
		"COBOL_DD_TRANFILE": i("TRANFILE.txt"), "COBOL_DD_CARDXREF": d("cardxref.txt"),
		"COBOL_DD_TRANTYPE": d("trantype.txt"), "COBOL_DD_TRANCATG": d("trancatg.txt"),
		"COBOL_DD_DATEPARM": i("DATEPARM.txt"), "COBOL_OUT_TRANREPT": o("REPT")})
	compare(check{"CBTRN03C report", "TRANREPT.txt", o("REPT"), 133, nil, false, false})

	// Export and import again: the five files must come back as they went in.
	run("cbexport.go", 0, map[string]string{
		"COBOL_DD_ACCTFILE": d("acctdata.txt"), "COBOL_DD_CARDFILE": d("carddata.txt"),
		"COBOL_DD_CUSTFILE": d("custdata.txt"), "COBOL_DD_XREFFILE": d("cardxref.txt"),
		"COBOL_DD_TRANSACT": i("TRANFILE.txt"), "COBOL_OUT_EXPFILE": o("EXP")})
	run("cbimport.go", 0, map[string]string{
		"COBOL_DD_EXPFILE": o("EXP"), "COBOL_OUT_ACCTOUT": o("ACCTOUT"), "COBOL_OUT_CARDOUT": o("CARDOUT"),
		"COBOL_OUT_CUSTOUT": o("CUSTOUT"), "COBOL_OUT_XREFOUT": o("XREFOUT"),
		"COBOL_OUT_TRNXOUT": o("TRNXOUT"), "COBOL_OUT_ERROUT": o("ERROUT")})
	compare(check{"CBIMPORT accounts", d("acctdata.txt"), o("ACCTOUT"), 300, []span{{123, 300}}, false, false})
	compare(check{"CBIMPORT cards", d("carddata.txt"), o("CARDOUT"), 150, []span{{92, 150}}, false, false})
	compare(check{"CBIMPORT customers", d("custdata.txt"), o("CUSTOUT"), 500, []span{{333, 500}}, false, false})
	compare(check{"CBIMPORT cross references", d("cardxref.txt"), o("XREFOUT"), 50, []span{{37, 50}}, false, false})
	compare(check{"CBIMPORT transactions", i("TRANFILE.txt"), o("TRNXOUT"), 350, []span{{331, 350}}, true, false})

	// Load the IMS database, unload it in a second process: the unload must be the load file.
	db := o("ims")
	os.MkdirAll(db, 0o755)
	run("paudblod.go", 0, map[string]string{"IMS_DB_DIR": db,
		"COBOL_DD_INFILE1": i("IMS_ROOTS.txt"), "COBOL_DD_INFILE2": i("IMS_CHILDREN.txt")})
	run("paudbunl.go", 0, map[string]string{"IMS_DB_DIR": db,
		"COBOL_OUT_OUTFIL1": o("ROOTS"), "COBOL_OUT_OUTFIL2": o("CHILDREN")})
	compare(check{"PAUDBUNL root segments", "PAUDBUNL_ROOTS.txt", o("ROOTS"), 100, nil, false, true})
	compare(check{"PAUDBUNL child segments", "PAUDBUNL_CHILDREN.txt", o("CHILDREN"), 206, nil, false, true})
}

// run starts one program as run_pipeline.go does and checks its exit code.
func run(prog string, want int, env map[string]string, args ...string) {
	exe := filepath.Join(os.TempDir(), "carddemo-"+strings.TrimSuffix(prog, ".go"))
	if runtime.GOOS == "windows" {
		exe += ".exe" // Windows starts a program only by a name with its extension
	}
	if out, err := exec.Command("go", "build", "-o", exe, prog).CombinedOutput(); err != nil {
		report(prog, false, "does not build: "+firstLine(out))
		return
	}
	defer os.Remove(exe)
	cmd := exec.Command(exe, args...)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if err := cmd.Start(); err != nil {
		report(prog, false, "does not start: "+err.Error())
		return
	}
	timer := time.AfterFunc(60*time.Second, func() { cmd.Process.Kill() })
	defer timer.Stop()
	cmd.Wait()
	if got := cmd.ProcessState.ExitCode(); got != want {
		report(prog, false, fmt.Sprintf("exit code %d, COBOL ends with %d", got, want))
	}
}

func compare(c check) {
	if !filepath.IsAbs(c.cobol) {
		c.cobol = filepath.Join("reference/cobol", c.cobol)
	}
	want, err := records(c.cobol, c.length)
	if err != nil {
		report(c.name, false, err.Error())
		return
	}
	got, err := records(c.got, c.length)
	if err != nil {
		report(c.name, false, err.Error())
		return
	}
	if c.keyed {
		sort.Slice(want, func(a, b int) bool { return bytes.Compare(want[a], want[b]) < 0 })
		sort.Slice(got, func(a, b int) bool { return bytes.Compare(got[a], got[b]) < 0 })
	}
	bad, first := 0, ""
	for n := 0; n < len(want) || n < len(got); n++ {
		var w, g []byte
		if n < len(want) {
			w = c.mask(want[n])
		}
		if n < len(got) {
			g = c.mask(got[n])
		}
		if bytes.Equal(w, g) {
			continue
		}
		bad++
		if first == "" {
			first = difference(n, w, g)
		}
	}
	if bad == 0 {
		report(c.name, true, fmt.Sprintf("%d records", len(want)))
		return
	}
	report(c.name, false, fmt.Sprintf("%d of %d records differ (Go wrote %d)\n%s", bad, len(want), len(got), first))
}

// mask blanks the skipped columns and drops the unused end of the record.
func (c check) mask(r []byte) []byte {
	b := append([]byte(nil), r...)
	if !c.binary {
		b = bytes.ReplaceAll(b, []byte{0}, []byte{' '})
	}
	for _, s := range c.skip {
		for k := s.from - 1; k < s.to && k < len(b); k++ {
			b[k] = ' '
		}
	}
	if c.binary {
		return b
	}
	return bytes.TrimRight(b, " ")
}

// records reads fixed-length records, each with or without a line end after it. It does not search for line ends:
// binary and packed fields may contain X'0A'. Text files with shorter lines are read line by line.
func records(path string, length int) ([][]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for p := 0; p < len(b); {
		e := p + length
		if e > len(b) || (e < len(b) && b[e] != '\n' && b[e] != '\r') {
			if nl := bytes.IndexByte(b[p:], '\n'); nl >= 0 && nl < length {
				e = p + nl
			} else if e > len(b) {
				e = len(b)
			}
		}
		out = append(out, bytes.TrimRight(b[p:e], "\r"))
		if e < len(b) && b[e] == '\r' {
			e++
		}
		if e < len(b) && b[e] == '\n' {
			e++
		}
		p = e
	}
	return out, nil
}

func difference(n int, w, g []byte) string {
	k := 0
	for k < len(w) && k < len(g) && w[k] == g[k] {
		k++
	}
	cut := func(b []byte) string {
		if k >= len(b) {
			return "(ends before)"
		}
		return fmt.Sprintf("%q", b[k:min(len(b), k+40)])
	}
	return fmt.Sprintf("      record %d, column %d\n      COBOL %s\n      Go    %s", n+1, k+1, cut(w), cut(g))
}

func firstLine(b []byte) string { s, _, _ := strings.Cut(string(b), "\n"); return s }

func report(name string, ok bool, text string) {
	word := "ok  "
	if !ok {
		word = "FAIL"
		failed++
	}
	fmt.Printf("%s  %-28s %s\n", word, name, text)
}
