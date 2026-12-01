// Ported from gem-agent cmd/grant_test.go at 32c85ba (v0.100.1), ADR-0001 / ADR-0046.

package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/nlink-jp/lagent/internal/config"
	"github.com/nlink-jp/lagent/internal/risk"
	"github.com/nlink-jp/lagent/internal/sandbox"
	"github.com/nlink-jp/lagent/internal/statedir"
	"github.com/nlink-jp/lagent/internal/tools"
	"github.com/nlink-jp/lagent/internal/uitext"
)

// newTestGranter builds the grant path over a real sandbox with the
// startup's own phase, buildConfinement: the registry, the live runner
// verified with the given startup roots, the watch, and the record sink
// the session's transcript is. A hand-built copy of that wiring stood
// here until ADR-0054 made the phase callable.
func newTestGranter(t *testing.T, startup []sandbox.AddedRoot, readLanePrompts bool) (*dirGranter, *[]map[string]any, *bytes.Buffer) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := sandbox.Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	t.Setenv(statedir.EnvRoot, t.TempDir())
	var out bytes.Buffer
	sess := newLiveSession()
	sess.stderr = &out
	sess.msgs = uitext.For(uitext.EN)
	sess.projectDir = underHome(t, "proj")
	sess.cfg = &config.Config{}
	sess.cfg.Sandbox.Enabled = true
	sess.cfg.Sandbox.ReadLanePrompts = readLanePrompts
	sess.cfg.Agent.ShellTimeoutSec = 5
	var fl runFlags
	for _, a := range startup {
		if a.Write {
			fl.addDir = append(fl.addDir, a.Dir)
		} else {
			fl.readDir = append(fl.readDir, a.Dir)
		}
	}
	home, _ := os.UserHomeDir()
	if err := buildConfinement(sess, fl, runSettings{}, admission{home: home}, sess.workArea); err != nil || !sess.registry.Confined() {
		t.Skipf("sandbox unverified here: %v", err)
	}
	// What startup printed (the lanes' and the file reads' notes) is not
	// what these tests measure: they read what a grant prints.
	out.Reset()
	// The session's transcript, from here on: what a grant records.
	var records []map[string]any
	sess.sessionLog = recordSink(func(kind string, data any) {
		if kind == "added_directories" {
			records = append(records, data.(map[string]any))
		}
	})
	return sess.granter, &records, &out
}

// recordSink is a transcript that hands each record to a function.
type recordSink func(kind string, data any)

func (r recordSink) Log(kind string, data any) error {
	r(kind, data)
	return nil
}

func runLane(t *testing.T, g *dirGranter, lane sandbox.Lane, command string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return g.shellExec.run(ctx, command, lane).Run()
}

// An upgrade takes effect everywhere (gem-agent ADR-0099 §12): the file tools,
// the verdict and the lanes write the root that was read-only.
func TestGrantUpgradesAReadRoot(t *testing.T) {
	ref := underHome(t, "ref")
	g, records, _ := newTestGranter(t, []sandbox.AddedRoot{{Dir: ref}}, false)
	target := filepath.Join(ref, "n.md")
	if v := risk.Classify("write_file", true, map[string]any{"path": target}, g.projectDir, "", g.registry.AddedDirs()...); v.Tier != risk.Block {
		t.Fatalf("before the upgrade the verdict is %v", v)
	}
	note, err := g.grant(context.Background(), ref, true, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, "(write)") {
		t.Fatalf("upgrade: %q %v", note, err)
	}
	if got := g.registry.AddedDirs(); len(got) != 1 || !got[0].Write {
		t.Fatalf("roots after the upgrade = %+v", got)
	}
	if v := risk.Classify("write_file", true, map[string]any{"path": target}, g.projectDir, "", g.registry.AddedDirs()...); v.Tier != risk.Safe {
		t.Errorf("after the upgrade the verdict is %v", v)
	}
	if err := runLane(t, g, sandbox.LaneWrite, "echo x > "+shellQuoteTest(target)); err != nil {
		t.Errorf("the write lane cannot write the upgraded root: %v", err)
	}
	if len(*records) != 1 || (*records)[0]["granted"].(map[string]string)["source"] != "slash" {
		t.Errorf("records = %v", *records)
	}
	if !g.factsStale.Load() {
		t.Error("the prompt is not marked for a rebuild")
	}
}

// A write root over a read root absorbs it: one entry remains, the
// write, and the note names the absorbed one.
func TestGrantAbsorbsAReadRootInside(t *testing.T) {
	outer := underHome(t, "outer")
	inner := filepath.Join(outer, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	g, _, _ := newTestGranter(t, []sandbox.AddedRoot{{Dir: inner}}, false)
	note, err := g.grant(context.Background(), outer, true, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, inner+" is now part of it") {
		t.Fatalf("absorb: %q %v", note, err)
	}
	if got := g.registry.AddedDirs(); len(got) != 1 || got[0].Dir != outer || !got[0].Write {
		t.Errorf("roots = %+v", got)
	}
	if err := runLane(t, g, sandbox.LaneWrite, "echo x > "+shellQuoteTest(filepath.Join(inner, "w"))); err != nil {
		t.Errorf("the absorbed directory is not writable: %v", err)
	}
	// Covered: a read root inside the write root changes nothing.
	note, err = g.grant(context.Background(), inner, false, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, "already inside") {
		t.Errorf("covered: %q %v", note, err)
	}
}

// A failed verification leaves the runner, the registry, the prompt and
// the watch as they were (§4, §12): a write root this process cannot
// write fails its probes.
func TestGrantFailedVerificationChangesNothing(t *testing.T) {
	g, records, _ := newTestGranter(t, nil, false)
	locked := underHome(t, "locked")
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	_, err := g.grant(context.Background(), locked, true, "slash", g.currentEpoch(), nil)
	if err == nil {
		t.Fatal("a root that fails its probes was added")
	}
	if len(g.registry.AddedDirs()) != 0 || len(*records) != 0 || g.factsStale.Load() || len(g.watch.roots) != 0 {
		t.Errorf("state changed: roots %v records %v stale %v watch %v", g.registry.AddedDirs(), *records, g.factsStale.Load(), g.watch.roots)
	}
	// The runner kept its profile: the write lane still cannot write the
	// locked directory's parent's sibling — nothing was added for it.
	if err := runLane(t, g, sandbox.LaneWrite, "echo x > "+shellQuoteTest(filepath.Join(filepath.Dir(locked), "sibling"))); err == nil {
		t.Error("the runner widened after a failed grant")
	}
	if g.registry.Enforcement() != (sandbox.Enforcement{Confined: true, ReadLane: true}) {
		t.Errorf("enforcement = %+v", g.registry.Enforcement())
	}
}

// A cancelled call and a grant from a session /clear has moved on from
// do not commit (§12 step 3).
func TestGrantDroppedWhenCancelledOrStale(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	notes := underHome(t, "notes")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := g.grant(ctx, notes, true, "request", g.currentEpoch(), nil); !errors.Is(err, errDropped) {
		t.Errorf("a cancelled grant: %v", err)
	}
	stale := g.currentEpoch()
	g.rotate(func() {})
	if _, err := g.grant(context.Background(), notes, true, "request", stale, nil); !errors.Is(err, errDropped) {
		t.Errorf("a late grant after /clear: %v", err)
	}
	if len(g.registry.AddedDirs()) != 0 {
		t.Errorf("a dropped grant committed: %v", g.registry.AddedDirs())
	}
	if _, err := g.grant(context.Background(), notes, true, "request", g.currentEpoch(), nil); err != nil {
		t.Errorf("a current grant: %v", err)
	}
}

// The read-lane opt-out survives a grant: the grant never turns the
// read lane on (§12 step 4).
func TestGrantKeepsTheReadLaneOptOut(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, true)
	notes := underHome(t, "notes")
	if _, err := g.grant(context.Background(), notes, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if g.registry.Enforcement().ReadLane {
		t.Error("a grant switched the read lane on")
	}
}

// A path that resolves through a link names its real path and adds
// nothing; the real path adds (§11). The note and record name the real
// path; the record of all roots carries each source.
func TestGrantThroughALinkAsksForTheRealPath(t *testing.T) {
	g, records, _ := newTestGranter(t, nil, false)
	real := underHome(t, "docs")
	link := filepath.Join(g.projectDir, "notes")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	_, err := g.grant(context.Background(), "notes", true, "slash", g.currentEpoch(), nil)
	if err == nil || !strings.Contains(err.Error(), real) {
		t.Fatalf("a link: %v", err)
	}
	if len(g.registry.AddedDirs()) != 0 {
		t.Fatal("a link was added")
	}
	if _, err := g.grant(context.Background(), real, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	ref := underHome(t, "ref")
	if _, err := g.grant(context.Background(), ref, false, "request", g.currentEpoch(), map[string]any{"reason": "the task reads it"}); err != nil {
		t.Fatal(err)
	}
	last := (*records)[len(*records)-1]
	if last["reason"] != "the task reads it" {
		t.Errorf("the request record = %v", last)
	}
	rec := g.record()["roots"].([]map[string]string)
	if len(rec) != 2 || rec[0]["source"] != "slash" || rec[1]["source"] != "request" || rec[1]["access"] != "read" {
		t.Errorf("the /clear record = %v", rec)
	}
	// RefuseRoot still decides: the home is refused.
	home, _ := os.UserHomeDir()
	if _, err := g.grant(context.Background(), home, true, "slash", g.currentEpoch(), nil); err == nil || !strings.Contains(err.Error(), "home directory") {
		t.Errorf("home: %v", err)
	}
}

// A write root granted mid-session joins the watch from the grant
// (§10): a file moved in after it is reported at /clear.
func TestGrantedWriteRootIsWatched(t *testing.T) {
	g, _, out := newTestGranter(t, nil, false)
	notes := underHome(t, "notes")
	if _, err := g.grant(context.Background(), notes, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(notes, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(notes, "d", "AGENTS.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	g.watch.report("clear", out, nil)
	if !strings.Contains(out.String(), "d/AGENTS.md (added)") {
		t.Errorf("the granted root was not watched: %q", out.String())
	}
}

// The model's entrance: registered with the operator-only verdict, and
// not in the delegated search agent's registry.
func TestRequestDirectoryToolAndSubset(t *testing.T) {
	// buildConfinement registers the tool where a human answers, as the
	// start does (ADR-0054 §2.1): what is read here is that registration.
	g, _, _ := newTestGranter(t, nil, false)
	tool, ok := g.registry.Get(requestDirectoryName)
	if !ok || !tool.Mutating {
		t.Fatalf("tool = %+v %v", tool, ok)
	}
	sub, err := g.registry.Subset("list_files", "read_file")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sub.Get(requestDirectoryName); ok {
		t.Error("a subset registry carries the request")
	}
	notes := underHome(t, "notes")
	out, err := tool.Run(context.Background(), map[string]any{"path": notes, "access": "read", "reason": "r"})
	if err != nil || !strings.Contains(out, "(read only)") {
		t.Errorf("run: %q %v", out, err)
	}
	if _, err := tool.Run(context.Background(), map[string]any{"path": notes, "access": "all", "reason": "r"}); err == nil {
		t.Error("an unknown access was accepted")
	}
}

func shellQuoteTest(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// §11's grammar: the rest of the line is the path, spaces and all; a
// bare /add-dir, /read-dir or /dirs lists the roots.
func TestAddDirSlashGrammar(t *testing.T) {
	var gotRest string
	var gotWrite bool
	reload := slashReloads{
		addDir: func(rest string, write bool) (string, bool) { gotRest, gotWrite = rest, write; return "added", false },
		dirs:   func() string { return "the list" },
	}
	msgs := uitext.For(uitext.EN)
	run := func(in string) string {
		out, _, _ := slashOutput(in, nil, nil, nil, nil, reload, nil, "", msgs, nil)
		return out
	}
	if out := run("/add-dir   ~/My Notes/2026  "); out != "added" || gotRest != "~/My Notes/2026" || !gotWrite {
		t.Errorf("/add-dir: %q rest=%q write=%v", out, gotRest, gotWrite)
	}
	if out := run("/read-dir /Volumes/A B"); out != "added" || gotRest != "/Volumes/A B" || gotWrite {
		t.Errorf("/read-dir: %q rest=%q write=%v", out, gotRest, gotWrite)
	}
	for _, in := range []string{"/add-dir", "/read-dir  ", "/dirs"} {
		if out := run(in); out != "the list" {
			t.Errorf("%q = %q, want the list", in, out)
		}
	}
}

// The typed case is not what is judged or installed (review of step 2,
// #1): a case variant lands as the volume's name.
func TestGrantJudgesTheVolumesName(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	notes := underHome(t, "notes")
	upper := strings.ToUpper(notes)
	if _, err := os.Stat(upper); err != nil {
		t.Skip("a case-sensitive volume")
	}
	if _, err := g.grant(context.Background(), upper, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if got := g.registry.AddedDirs(); len(got) != 1 || got[0].Dir != notes {
		t.Errorf("installed %+v, want %s", got, notes)
	}
	home, _ := os.UserHomeDir()
	if _, err := g.grant(context.Background(), strings.ToUpper(home), true, "slash", g.currentEpoch(), nil); err == nil || !strings.Contains(err.Error(), "home directory") {
		t.Errorf("the home in capitals: %v", err)
	}
}

// A grant cancelled while its probes run does not commit (#3), and
// /clear racing grants leaves one consistent state (#2; run with -race).
func TestGrantCancelledMidVerificationAndClearRace(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	notes := underHome(t, "notes")
	ctx, cancel := context.WithCancel(context.Background())
	// The call is cancelled while the profiles are built and probed —
	// after the first check passed (review of v0.94.0, #9).
	probed := false
	g.build = func(on bool, p, w string, d []string, c map[string]string, pp, pr []string, a []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		probed = true
		cancel()
		return buildLanes(on, p, w, d, c, pp, pr, a)
	}
	if _, err := g.grant(ctx, notes, true, "request", g.currentEpoch(), nil); !errors.Is(err, errDropped) || !probed {
		t.Errorf("a grant cancelled mid-verification: %v (probed %v)", err, probed)
	}
	if len(g.registry.AddedDirs()) != 0 || len(g.watch.roots) != 0 {
		t.Fatalf("a cancelled grant committed: %v %v", g.registry.AddedDirs(), g.watch.roots)
	}
	g.build = nil
	dirs := []string{underHome(t, "a"), underHome(t, "b"), underHome(t, "c")}
	results := make(chan error, len(dirs))
	for _, d := range dirs {
		d := d
		epoch := g.currentEpoch()
		go func() {
			_, err := g.grant(context.Background(), d, false, "request", epoch, nil)
			results <- err
		}()
	}
	for i := 0; i < 3; i++ {
		g.rotate(func() { _ = g.record() })
	}
	committed := 0
	for range dirs {
		if err := <-results; err == nil {
			committed++
		} else if !errors.Is(err, errDropped) {
			t.Errorf("a racing grant: %v", err)
		}
	}
	if got := len(g.registry.AddedDirs()); got != committed {
		t.Errorf("%d grants reported success, %d roots installed", committed, got)
	}
}

// A name stored decomposed — a Japanese name another tool created — is
// added by the composed spelling the IME types: the volume finds it
// under either, and only a link asks for the real path (review of
// v0.94.0, #2).
func TestGrantAcceptsAnotherUnicodeForm(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	base := filepath.Dir(underHome(t, "x"))
	stored := filepath.Join(base, "\u30c8\u3099"+"キュメント")
	if err := os.Mkdir(stored, 0o755); err != nil {
		t.Fatal(err)
	}
	typed := filepath.Join(base, "ドキュメント")
	if _, err := os.Stat(typed); err != nil {
		t.Skip("this volume does not fold Unicode forms")
	}
	note, err := g.grant(context.Background(), typed, true, "slash", g.currentEpoch(), nil)
	if err != nil {
		t.Fatalf("the composed spelling: %v", err)
	}
	if got := g.registry.AddedDirs(); len(got) != 1 || got[0].Dir != stored || !strings.Contains(note, stored) {
		t.Errorf("installed %+v (%q), want the stored name %q", got, note, stored)
	}
}

// A FIFO is refused at once, not waited on (review of v0.94.0, #1): the
// model can make one in the project and suggest /add-dir on it.
func TestGrantRefusesAFIFOWithoutBlocking(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	if err := syscall.Mkfifo(filepath.Join(g.projectDir, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := g.grant(context.Background(), "pipe", true, "slash", g.currentEpoch(), nil)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a FIFO was added")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the grant blocked on a FIFO")
	}
	// The lock was not left held: the next /clear proceeds.
	g.rotate(func() {})
}

// A write root over a write root it absorbs says that root's unreported
// changes in the grant's note — what the TUI shows — and records them
// (review of v0.94.0, #4).
func TestGrantAbsorbingAWriteRootReportsItsChanges(t *testing.T) {
	outer := underHome(t, "outer")
	inner := filepath.Join(outer, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	g, _, out := newTestGranter(t, nil, false)
	var changes []map[string]any
	log := g.log
	g.log = func(kind string, data any) error {
		if kind == "persistent_changes" {
			changes = append(changes, data.(map[string]any))
		}
		return log(kind, data)
	}
	if _, err := g.grant(context.Background(), inner, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, "AGENTS.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	note, err := g.grant(context.Background(), outer, true, "slash", g.currentEpoch(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(note, inner+" is now part of it") || !strings.Contains(note, "AGENTS.md (added)") {
		t.Errorf("note = %q", note)
	}
	if len(changes) != 1 || changes[0]["root"] != inner || changes[0]["reason"] != "absorbed" {
		t.Errorf("records = %v", changes)
	}
	if out.Len() != 0 {
		t.Errorf("the watch printed past the note: %q", out.String())
	}
	if got := g.registry.AddedDirs(); len(got) != 1 || got[0].Dir != outer {
		t.Errorf("roots = %+v", got)
	}
}

// An unconfined session keeps its runner: there is no cage to verify,
// every command asks, and the grant reaches the file tools only
// (gem-agent ADR-0099 §12 step 4; review of v0.94.0, #8).
func TestGrantInAnUnconfinedSessionKeepsTheRunner(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	ran := false
	unconfined := func(ctx context.Context, command string, lane sandbox.Lane) *exec.Cmd {
		ran = true
		return exec.CommandContext(ctx, "/usr/bin/true")
	}
	g.shellExec.set(unconfined)
	g.registry.SetLaneExec(g.shellExec.run, sandbox.Enforcement{})
	g.build = func(bool, string, string, []string, map[string]string, []string, []string, []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		t.Error("an unconfined session built and probed a profile")
		return nil, sandbox.Enforcement{}, nil, nil, errors.New("unexpected")
	}
	notes := underHome(t, "notes")
	note, err := g.grant(context.Background(), notes, true, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, "shell commands still ask") {
		t.Fatalf("grant: %q %v", note, err)
	}
	if len(g.registry.AddedDirs()) != 1 || g.registry.Enforcement() != (sandbox.Enforcement{}) {
		t.Errorf("roots %v enforcement %+v", g.registry.AddedDirs(), g.registry.Enforcement())
	}
	if err := runLane(t, g, sandbox.LaneWrite, "true"); err != nil || !ran {
		t.Errorf("the runner was replaced: %v (ran %v)", err, ran)
	}
}

// The operator's words are the catalog's: /dirs and the grant's note in
// Japanese, each line ending as the other slash outputs do.
func TestGrantSpeaksTheOperatorsLanguage(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	g.msgs = uitext.For(uitext.JA)
	if got := g.listing(); !strings.Contains(got, "追加ディレクトリはありません") || !strings.HasSuffix(got, "\n") {
		t.Errorf("listing = %q", got)
	}
	notes := underHome(t, "notes")
	note, err := g.grant(context.Background(), notes, false, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, "を足しました（読み取りのみ）") || !strings.Contains(note, "--read-dir") {
		t.Errorf("note = %q %v", note, err)
	}
	if got := g.listing(); !strings.Contains(got, "追加: "+notes+"（読み取りのみ、このセッションで入力）") {
		t.Errorf("listing = %q", got)
	}
	link := filepath.Join(g.projectDir, "l")
	if err := os.Symlink(notes, link); err != nil {
		t.Fatal(err)
	}
	if _, err := g.grant(context.Background(), "l", true, "slash", g.currentEpoch(), nil); err == nil || !strings.Contains(err.Error(), "/add-dir "+notes) {
		t.Errorf("a link names the line to type: %v", err)
	}
}

// The check after the open (re-review #1): the typed path must still
// name, through no link, the directory that was opened — a link swapped
// in, or another directory swapped back, between the link check and the
// open is a change, not a grant.
func TestTypedStillNamesTheOpenedDirectory(t *testing.T) {
	base := filepath.Dir(underHome(t, "x"))
	typed := filepath.Join(base, "x")
	other := filepath.Join(base, "other")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(other)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	// x is a directory, but not the one opened (swapped back after the
	// open followed a link to other).
	if typedStillNames(typed, root) {
		t.Error("another directory under the typed name passed")
	}
	// x is now the link the open followed.
	if err := os.Remove(typed); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, typed); err != nil {
		t.Fatal(err)
	}
	if typedStillNames(typed, root) {
		t.Error("a link under the typed name passed")
	}
	if !typedStillNames(other, root) {
		t.Error("the opened directory under its own name was refused")
	}
}

// A request's result is the model's, in English whatever the operator's
// language; an absorbed root's changes go to the operator's notices,
// not to the model that may have made them (re-review #2).
func TestGrantRequestSpeaksToEachReader(t *testing.T) {
	outer := underHome(t, "outer")
	inner := filepath.Join(outer, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	g, _, _ := newTestGranter(t, nil, false)
	g.msgs = uitext.For(uitext.JA)
	g.watch.msgs = g.msgs // as runREPL builds both from one catalog
	var notices []string
	g.notice = func(s string) { notices = append(notices, s) }
	if _, err := g.grant(context.Background(), inner, true, "slash", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, "AGENTS.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := g.grant(context.Background(), outer, true, "request", g.currentEpoch(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result, "added "+outer) || strings.Contains(result, "AGENTS.md") {
		t.Errorf("the model's result = %q", result)
	}
	if len(notices) != 1 || !strings.Contains(notices[0], "AGENTS.md") || !strings.Contains(notices[0], "追加ディレクトリ") {
		t.Errorf("the operator's notices = %q", notices)
	}
}

// The probes' leftovers reach the operator, never the model (ADR-0046
// §4): a probe file left in a synced folder is copied to everyone who
// shares it. A typed command carries them in its note or its error; a
// request's result and error go to the model, so they go to the
// operator's notices. The build's other notes are startup's and are not
// repeated (review of the first cut).
func TestGrantReportsTheProbesLeftovers(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	stuck := []string{"/x/.lagent-root-probe-1"}
	leftover := sandbox.LeftoverNote(stuck)
	fail := false
	g.build = func(on bool, p, w string, d []string, c map[string]string, pp, pr []string, a []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		fn, enf, _, _, err := buildLanes(on, p, w, d, c, pp, pr, a)
		if fail {
			return nil, sandbox.Enforcement{}, nil, stuck, errors.New("probe failed")
		}
		return fn, enf, []string{"read lane disabled: startup said so"}, stuck, err
	}
	var notices []string
	g.notice = func(s string) { notices = append(notices, s) }
	note, err := g.grant(context.Background(), underHome(t, "typed"), true, "slash", g.currentEpoch(), nil)
	if err != nil || !strings.Contains(note, leftover) || strings.Contains(note, "startup said so") {
		t.Errorf("a typed grant's note = %q (%v), want the leftover and nothing else from the build", note, err)
	}
	note, err = g.grant(context.Background(), underHome(t, "requested"), true, "request", g.currentEpoch(), nil)
	if err != nil || strings.Contains(note, leftover) {
		t.Errorf("a request's result carries the leftover to the model: %q (%v)", note, err)
	}
	if len(notices) != 1 || notices[0] != leftover {
		t.Errorf("notices = %v, want the leftover once", notices)
	}
	fail, notices = true, nil
	if _, err := g.grant(context.Background(), underHome(t, "refused-typed"), true, "slash", g.currentEpoch(), nil); err == nil || !strings.Contains(err.Error(), leftover) {
		t.Errorf("a refused typed grant's error = %v, want the leftover", err)
	}
	_, err = g.grant(context.Background(), underHome(t, "refused-request"), true, "request", g.currentEpoch(), nil)
	if err == nil || strings.Contains(err.Error(), leftover) {
		t.Errorf("a refused request's error carries the leftover to the model: %v", err)
	}
	if len(notices) != 1 || notices[0] != leftover {
		t.Errorf("notices after a refused request = %v, want the leftover", notices)
	}
	// The two other exits that do not commit (pre-release review): a
	// build whose enforcement changed, and a grant dropped mid-probe.
	fail, notices = false, nil
	g.build = func(on bool, p, w string, d []string, c map[string]string, pp, pr []string, a []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		fn, _, _, _, err := buildLanes(on, p, w, d, c, pp, pr, a)
		return fn, sandbox.Enforcement{}, nil, stuck, err
	}
	if _, err := g.grant(context.Background(), underHome(t, "changed"), true, "slash", g.currentEpoch(), nil); err == nil || !strings.Contains(err.Error(), leftover) {
		t.Errorf("a grant whose enforcement changed: err %v, want the leftover", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	g.build = func(on bool, p, w string, d []string, c map[string]string, pp, pr []string, a []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		fn, enf, _, _, err := buildLanes(on, p, w, d, c, pp, pr, a)
		cancel()
		return fn, enf, nil, stuck, err
	}
	if _, err := g.grant(ctx, underHome(t, "dropped"), true, "slash", g.currentEpoch(), nil); !errors.Is(err, errDropped) || !strings.Contains(err.Error(), leftover) {
		t.Errorf("a dropped grant: %v, want the leftover in the error", err)
	}
	// A typed command runs inside the TUI's Update: a notice would wait on
	// the event loop it is running on, so its error carries the line.
	if len(notices) != 0 {
		t.Errorf("a typed command sent a notice = %v", notices)
	}
}

// Every interactive turn goes through announceGrant before the model
// runs, so a directory granted since the last turn reaches the model in
// a facts message (ADR-0046). Since ADR-0054 every front end starts its
// turns in liveSession.turn: the agent runs in exactly one place, right
// after the announcement, and the three interactive sites (TUI, piped
// REPL, REPL) call it. One-shot calls it too, where no grant can happen.
func TestEveryInteractiveTurnAnnouncesGrants(t *testing.T) {
	lines := strings.Split(wiringSource(t), "\n")
	runs := 0
	for i, l := range lines {
		if !strings.Contains(l, "ag.Run(") {
			continue
		}
		runs++
		if i == 0 || !strings.Contains(lines[i-1], "announceGrant()") {
			t.Errorf("the agent runs without a grant announced first: %s", strings.TrimSpace(l))
		}
	}
	if runs != 1 {
		t.Errorf("found %d ag.Run sites in the session wiring, want 1 (liveSession.turn)", runs)
	}
	interactive := 0
	for _, l := range lines {
		if strings.Contains(l, "turn(turnCtx,") && !strings.Contains(l, "fl.prompt") {
			interactive++
		}
	}
	if interactive != 3 {
		t.Errorf("found %d interactive turn sites, want 3 (TUI, piped REPL, REPL)", interactive)
	}
}

// A call opens only the added roots its paths lie in, so a stale share
// cannot stall a read that has nothing to do with it (ADR-0041 §1).
func TestChildOpensOnlyTheRootsACallNames(t *testing.T) {
	added := []sandbox.AddedRoot{{Dir: "/Users/op/notes", Write: true}, {Dir: "/Volumes/stale"}}
	for _, c := range []struct {
		args map[string]any
		want int
	}{
		{map[string]any{"path": "src/a.go"}, 0},
		{map[string]any{"path": "/Users/op/notes/a.md"}, 1},
		{map[string]any{"paths": []any{"/Users/op/notes/a.md", "/Volumes/stale/b"}}, 2},
		{map[string]any{"path": "/Users/op/notes-other/a.md"}, 0},
		{map[string]any{"path": "../notes/a.md"}, 1},
	} {
		if got := rootsNamedBy(added, c.args, "/Users/op/proj"); len(got) != c.want {
			t.Errorf("%v: %v, want %d", c.args, got, c.want)
		}
	}
}

// A notice is sent with the grant lock released: prog.Send waits on the
// TUI's event loop, which may itself be waiting on that lock.
func TestGrantSendsNoticesOutsideTheLock(t *testing.T) {
	g, _, _ := newTestGranter(t, nil, false)
	stuck := []string{"/nowhere/left-behind"}
	g.build = func(on bool, p, w string, d []string, c map[string]string, pp, pr []string, a []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, []string, error) {
		fn, enf, _, _, err := buildLanes(on, p, w, d, c, pp, pr, a)
		return fn, enf, nil, stuck, err
	}
	sent := 0
	g.notice = func(string) {
		sent++
		if !g.mu.TryLock() {
			t.Error("a notice was sent with the grant lock held")
			return
		}
		g.mu.Unlock()
	}
	if _, err := g.grant(context.Background(), underHome(t, "noticed"), true, "request", g.currentEpoch(), nil); err != nil {
		t.Fatal(err)
	}
	if sent == 0 {
		t.Error("no notice was sent")
	}
}

// A root /clear dropped leaves the sources and the watch, and the
// transcript in use says what is in force (ADR-0047).
func TestForgetDroppedRoots(t *testing.T) {
	lost, kept := underHome(t, "lost"), underHome(t, "kept")
	registry, err := tools.New(t.TempDir(), nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.AddDirs([]sandbox.AddedRoot{{Dir: kept, Write: true}}); err != nil {
		t.Fatal(err)
	}
	var records []map[string]any
	g := &dirGranter{
		registry: registry,
		sources:  map[string]string{lost: "config", kept: "slash"},
		log: func(kind string, data any) error {
			if kind == "added_directories" {
				records = append(records, data.(map[string]any))
			}
			return nil
		},
	}
	g.forget([]string{lost})
	if _, ok := g.sources[lost]; ok || g.sources[kept] != "slash" {
		t.Errorf("sources = %v", g.sources)
	}
	if len(records) != 1 {
		t.Fatalf("records = %v", records)
	}
	roots := records[0]["roots"].([]map[string]string)
	if len(roots) != 1 || roots[0]["dir"] != kept {
		t.Errorf("recorded roots = %v", roots)
	}
}
