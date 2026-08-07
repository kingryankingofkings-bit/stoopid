// SPDX-License-Identifier: Apache-2.0
// gencorpus materializes the frozen validation corpus (M-10): 160 invalid
// and 80 valid cases across the four problem families, from a fixed seed
// and the declarative class matrix in internal/fixture. It writes each case
// plus corpus-manifest.json with per-case and aggregate digests.
//
// Contract-level cases are contract JSON documents; capsule-level cases are
// real .awc capsules produced by the product and then mutated, so the
// harness exercises the same code paths a user would.
//
// usage: gencorpus --out DIR --aw BIN --image sha256:... [--seed N]
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/canon"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/capsule"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/fixture"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
)

func main() {
	out := flag.String("out", "testdata/corpus", "corpus output directory")
	aw := flag.String("aw", "dist/assureweave", "path to the assureweave binary")
	image := flag.String("image", "", "pinned runner image id (sha256:...)")
	seed := flag.Int64("seed", fixture.DefaultCorpusSpec().Seed, "PRNG seed")
	flag.Parse()
	if *image == "" {
		fmt.Fprintln(os.Stderr, "--image is required")
		os.Exit(2)
	}
	if err := generate(*out, *aw, *image, *seed); err != nil {
		fmt.Fprintln(os.Stderr, "gencorpus:", err)
		os.Exit(1)
	}
}

type caseRec struct {
	ID       string
	Family   string
	Kind     string
	Critical bool
	Class    string
	Path     string
	SHA256   string
	Hint     string
	Outcome  string
}

func generate(outDir, aw, image string, seed int64) error {
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	for _, d := range []string{"invalid", "valid"} {
		if err := os.MkdirAll(filepath.Join(outDir, d), 0o755); err != nil {
			return err
		}
	}
	spec := fixture.DefaultCorpusSpec()
	spec.Seed = seed
	r := rand.New(rand.NewSource(seed))

	// A single golden capsule is produced once and reused as the base for
	// every capsule-level mutation, so capsule cases stay deterministic.
	golden, err := buildGoldenCapsule(aw, image)
	if err != nil {
		return fmt.Errorf("golden capsule: %w", err)
	}

	var cases []caseRec

	classes := fixture.InvalidClasses()
	perFamilyCritical := map[string]int{}
	for _, mc := range classes {
		for v := 0; v < spec.InvalidPerClass; v++ {
			id := fmt.Sprintf("INV-%s-%s-%02d", strings.TrimPrefix(mc.Family, "P-"), strings.ToUpper(shortClass(mc.Class)), v)
			// Two highest-impact variants per class are critical => 16/family.
			critical := v < 2 && perFamilyCritical[mc.Family] < spec.CriticalPerFam
			if critical {
				perFamilyCritical[mc.Family]++
			}
			var relPath, outcomeRel string
			if mc.CapsuleMutation != "" {
				relPath = filepath.Join("invalid", id+".awc")
				data, err := mutateCapsule(golden, mc.CapsuleMutation, v)
				if err != nil {
					return fmt.Errorf("%s: %w", id, err)
				}
				if err := os.WriteFile(filepath.Join(outDir, relPath), data, 0o644); err != nil {
					return err
				}
			} else {
				relPath = filepath.Join("invalid", id+".json")
				doc := fixture.BaseContract(image)
				mc.Apply(doc, v)
				contract := fixture.Marshal(doc)
				if err := os.WriteFile(filepath.Join(outDir, relPath), contract, 0o644); err != nil {
					return err
				}
				outcomeRel = filepath.ToSlash(filepath.Join("invalid", id+".outcome.json"))
				capsuleRel := filepath.ToSlash(filepath.Join("invalid", id+".produced.awc"))
				o, perr := runPipeline(aw, image, contract, id, outDir, capsuleRel)
				if perr != nil {
					return fmt.Errorf("%s pipeline: %w", id, perr)
				}
				if err := writeOutcome(outDir, outcomeRel, o); err != nil {
					return err
				}
			}
			cases = append(cases, caseRec{
				ID: id, Family: mc.Family, Kind: "invalid", Critical: critical,
				Class: mc.Class, Path: filepath.ToSlash(relPath), Outcome: outcomeRel,
				Hint: "must be detected as non-passing",
			})
		}
	}

	// Valid cases: 20 per family. Family assignment labels which problem
	// family's false-rejection risk the variant probes.
	families := []string{"P-01", "P-02", "P-03", "P-04"}
	for _, fam := range families {
		for v := 0; v < spec.ValidPerFamily; v++ {
			id := fmt.Sprintf("VAL-%s-%02d", strings.TrimPrefix(fam, "P-"), v)
			doc := fixture.BaseContract(image)
			fixture.ValidVariant(doc, fam, v, r)
			relPath := filepath.Join("valid", id+".json")
			contract := fixture.Marshal(doc)
			if err := os.WriteFile(filepath.Join(outDir, relPath), contract, 0o644); err != nil {
				return err
			}
			outcomeRel := filepath.ToSlash(filepath.Join("valid", id+".outcome.json"))
			capsuleRel := filepath.ToSlash(filepath.Join("valid", id+".produced.awc"))
			o, perr := runPipeline(aw, image, contract, id, outDir, capsuleRel)
			if perr != nil {
				return fmt.Errorf("%s pipeline: %w", id, perr)
			}
			if err := writeOutcome(outDir, outcomeRel, o); err != nil {
				return err
			}
			cases = append(cases, caseRec{
				ID: id, Family: fam, Kind: "valid", Critical: false,
				Class: "valid-variant", Path: filepath.ToSlash(relPath), Outcome: outcomeRel,
				Hint: "must not be falsely rejected",
			})
		}
	}

	// The canonical golden capsule is itself a valid case (all four families).
	goldenPath := filepath.Join("valid", "VAL-CANONICAL-CAPSULE.awc")
	if err := os.WriteFile(filepath.Join(outDir, goldenPath), golden, 0o644); err != nil {
		return err
	}
	cases = append(cases, caseRec{
		ID: "VAL-CANONICAL-CAPSULE", Family: "P-03", Kind: "valid", Critical: false,
		Class: "canonical-release-example", Path: filepath.ToSlash(goldenPath),
		Hint: "the shipped example must always pass",
	})

	// Digest every case and freeze the corpus.
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	agg := make([]string, 0, len(cases))
	items := make([]any, 0, len(cases))
	for i := range cases {
		data, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(cases[i].Path)))
		if err != nil {
			return err
		}
		cases[i].SHA256 = canon.SHA256Hex(data)
		agg = append(agg, cases[i].ID+":"+cases[i].SHA256)
		items = append(items, map[string]any{
			"id": cases[i].ID, "family": cases[i].Family, "kind": cases[i].Kind,
			"critical": cases[i].Critical, "class": cases[i].Class,
			"path": cases[i].Path, "sha256": cases[i].SHA256, "expect_hint": cases[i].Hint,
			"outcome": cases[i].Outcome,
		})
	}
	sort.Strings(agg)
	man := map[string]any{
		"schema_version": "1.0", "seed": seed,
		"cases":         items,
		"corpus_digest": canon.SHA256Hex([]byte(strings.Join(agg, "\n"))),
	}
	b, err := canon.MarshalCanonical(man)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "corpus-manifest.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}

	invalid, valid, critical := 0, 0, 0
	for _, c := range cases {
		if c.Kind == "invalid" {
			invalid++
			if c.Critical {
				critical++
			}
		} else {
			valid++
		}
	}
	fmt.Printf("corpus: %d invalid (%d critical), %d valid, digest %.16s\n", invalid, critical, valid, man["corpus_digest"])
	return nil
}

func shortClass(c string) string {
	parts := strings.Split(c, "-")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteByte(p[0])
	}
	return b.String()
}

// buildGoldenCapsule runs the real product end to end in a temp project and
// returns the resulting passing capsule bytes.
func buildGoldenCapsule(aw, image string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "aw-corpus-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	run := func(args ...string) error {
		cmd := exec.Command(aw, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "SOURCE_DATE_EPOCH=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %v: %s", args, err, out)
		}
		return nil
	}
	if err := run("init", "--example", "--dir", ".", "--runner-image", image); err != nil {
		return nil, err
	}
	if err := run("compile", "--contract", "assureweave.json", "--out", "assureweave.lock.json"); err != nil {
		return nil, err
	}
	if err := run("verify", "--lock", "assureweave.lock.json"); err != nil {
		return nil, err
	}
	if err := run("pack", "--lock", "assureweave.lock.json", "--out", "golden.awc"); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, "golden.awc"))
}

// mutateCapsule applies a capsule-level seeded fault to the golden capsule.
func mutateCapsule(golden []byte, mutation string, variant int) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "aw-mutate-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	src := filepath.Join(tmp, "golden.awc")
	if err := os.WriteFile(src, golden, 0o644); err != nil {
		return nil, err
	}
	m, files, err := capsule.Read(src)
	if err != nil {
		return nil, err
	}

	// Raw byte mutations that must corrupt the archive itself.
	switch mutation {
	case "archive-traversal":
		return buildTraversalArchive(variant)
	case "truncate-evidence":
		// Interrupted atomic write: the archive is cut mid-stream.
		cut := len(golden) * (60 + variant*5) / 100
		if cut < 32 {
			cut = 32
		}
		return append([]byte(nil), golden[:cut]...), nil
	case "corrupt-blob":
		// Flip a byte inside the compressed stream (corrupt backup class).
		out := append([]byte(nil), golden...)
		pos := len(out) / 2
		out[pos] ^= byte(1 << (variant % 8))
		return out, nil
	}

	entries := make([]capsule.Entry, 0, len(files))
	keep := func(p string, d []byte) {
		entries = append(entries, capsule.Entry{Path: p, MediaType: "application/octet-stream", Data: d})
	}
	man := *m

	switch mutation {
	case "substitute-artifact":
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			if strings.HasPrefix(p, "artifacts/") {
				mod := append([]byte(nil), d...)
				mod[len(mod)-1-(variant%4)] ^= 0xff
				keep(p, mod)
				continue
			}
			keep(p, d)
		}
	case "wrong-subject":
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
				ev, derr := policy.DecodeEvidence(d)
				if derr == nil && ev.ArtifactSubject != "" {
					ev.ArtifactSubject = strings.Repeat(fmt.Sprintf("%x", (variant+3)%16), 64)
					nb, merr := canon.MarshalCanonical(ev.Value())
					if merr == nil {
						keep(p, nb)
						continue
					}
				}
			}
			keep(p, d)
		}
	case "manifest-mismatch":
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			keep(p, d)
		}
		man.ArtifactSubject = strings.Repeat(fmt.Sprintf("%x", (variant+5)%16), 64)
	case "drop-evidence":
		// Skipped subcheck: a package-stage evidence record disappears.
		targets := []string{"OB-SMOKE", "OB-TRANSFORM", "OB-NETDENY", "OB-PACKAGE", "OB-SMOKE"}
		target := targets[variant%len(targets)]
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
				if ev, derr := policy.DecodeEvidence(d); derr == nil && ev.ObligationID == target {
					continue
				}
			}
			keep(p, d)
		}
	case "stale-source":
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
				if ev, derr := policy.DecodeEvidence(d); derr == nil {
					ev.SourceDigest = strings.Repeat(fmt.Sprintf("%x", (variant+7)%16), 64)
					if nb, merr := canon.MarshalCanonical(ev.Value()); merr == nil {
						keep(p, nb)
						continue
					}
				}
			}
			keep(p, d)
		}
	case "coerce-state":
		// A non-pass state rewritten as pass, with an unchanged detail that
		// reveals the coercion attempt.
		nonPass := []string{"fail", "missing", "skipped", "stale", "invalid"}
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
				if ev, derr := policy.DecodeEvidence(d); derr == nil && ev.ObligationID == "OB-SMOKE" {
					ev.EvidenceType = "ablation_result" // domain-separated forgery
					ev.Detail = "coerced from " + nonPass[variant%len(nonPass)]
					if nb, merr := canon.MarshalCanonical(ev.Value()); merr == nil {
						keep(p, nb)
						continue
					}
				}
			}
			keep(p, d)
		}
	case "conflicting-evidence":
		for p, d := range files {
			if p == "manifest.json" || p == "meta/checksums.sha256" {
				continue
			}
			keep(p, d)
			if strings.HasPrefix(p, "evidence/") && strings.HasSuffix(p, "/normalized.json") {
				if ev, derr := policy.DecodeEvidence(d); derr == nil && ev.ObligationID == "OB-TRANSFORM" {
					dup := *ev
					dup.ID = fmt.Sprintf("EV-CONFLICT%015d", variant)
					dup.State = "fail"
					dup.Detail = "conflicting current result"
					if nb, merr := canon.MarshalCanonical(dup.Value()); merr == nil {
						keep("evidence/"+dup.ID+"/normalized.json", nb)
					}
				}
			}
		}
	default:
		return nil, fmt.Errorf("unknown capsule mutation %q", mutation)
	}

	dst := filepath.Join(tmp, "mutated.awc")
	if err := capsule.Pack(dst, man, entries, time.Unix(0, 0)); err != nil {
		return nil, err
	}
	return os.ReadFile(dst)
}

// buildTraversalArchive emits a hostile archive with path traversal,
// duplicate entries, or a link entry, depending on the variant.
func buildTraversalArchive(variant int) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "aw-hostile-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	p := filepath.Join(tmp, "hostile.awc")
	if err := writeHostileArchive(p, variant); err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}
