// SPDX-License-Identifier: Apache-2.0
package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/intoto"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/sarif"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/slsa"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/adapter/spdx"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/ceir"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/policy"
	"github.com/kingryankingofkings-bit/stoopid/assureweave/internal/store"
)

// runImport satisfies an imported-oracle obligation from its declared
// import file (WF-03). Unsupported versions or wrong types become invalid,
// never guessed (FR-020); original bytes are retained as a blob (FR-022).
func (x *Executor) runImport(run *store.Run, ob *ceir.Obligation, ev *policy.Evidence, fail func(state, detail string) (*policy.Evidence, string)) (*policy.Evidence, string) {
	var decl *ceir.ImportDecl
	for i := range x.Plan.Contract.Imports {
		d := &x.Plan.Contract.Imports[i]
		if d.ObligationID == ob.ID {
			decl = d
			break
		}
	}
	if decl == nil {
		return fail(ceir.StateMissing, "no import declared for imported-oracle obligation")
	}
	if decl.Adapter != ob.Oracle.Adapter {
		return fail(ceir.StateInvalid, fmt.Sprintf("declared adapter %q does not match oracle adapter %q", decl.Adapter, ob.Oracle.Adapter))
	}
	path := filepath.Join(x.ContractDir, filepath.FromSlash(decl.File))
	data, err := os.ReadFile(path)
	if err != nil {
		return fail(ceir.StateMissing, "import file unreadable: "+err.Error())
	}
	if int64(len(data)) > 16<<20 {
		return fail(ceir.StateInvalid, "import file exceeds 16 MiB")
	}

	var res *adapter.Result
	switch decl.Adapter {
	case "sarif":
		res, err = sarif.Import(data, decl.ExpectedSubject)
	case "intoto":
		res, err = intoto.Import(data, decl.ExpectedSubject)
	case "slsa":
		res, err = slsa.Import(data, decl.ExpectedSubject)
	case "spdx":
		res, err = spdx.Import(data, decl.ExpectedSubject)
	default:
		return fail(ceir.StateInvalid, "unsupported adapter "+decl.Adapter)
	}
	if err != nil {
		var ie *adapter.InvalidError
		if errors.As(err, &ie) {
			return fail(ceir.StateInvalid, ie.Error())
		}
		return fail(ceir.StateError, "adapter: "+err.Error())
	}
	// Version pin: the obligation's declared adapter_version must match the
	// adapter's exact supported version, or the evidence is invalid.
	if ob.Oracle.AdapterVersion != res.AdapterVersion {
		return fail(ceir.StateInvalid, fmt.Sprintf("obligation pins adapter version %q; adapter supports exactly %q", ob.Oracle.AdapterVersion, res.AdapterVersion))
	}

	// Retain original bytes immutably.
	digest, size, perr := x.Store.PutBlob(readerOf(data), 16<<20)
	if perr != nil {
		return fail(ceir.StateError, "blob store: "+perr.Error())
	}
	ev.RawRefs = append(ev.RawRefs, policy.RawRef{Name: "original." + decl.Adapter, SHA256: digest, Bytes: size})
	ev.EvidenceType = res.EvidenceType
	ev.AdapterType = decl.Adapter
	ev.AdapterVersion = res.AdapterVersion
	ev.OriginalDigest = res.OriginalSHA256
	ev.LossMapDigest = adapter.LossMapDigest(res.LossMap)
	if res.Subject != "" {
		ev.ArtifactSubject = res.Subject
	}
	ev.State = res.Verdict
	ev.Detail = res.Detail
	ev.EndedAt = x.now()
	x.commitEvidence(run, ob, ev)
	x.progressf("%-7s %s (%s)", ev.State, ob.ID, truncate(ev.Detail, 100))
	x.emit("end", ob.ID, ev.State, 0)
	return ev, ""
}
