package main

// Capability confinement — the no-escape checker (docs/effects.md, stage 2).
//
// A higher-order parameter (one whose type contains a function: a bare
// callback or a capability record) is CONFINED if the function only ever
// exercises it, never keeps it. Allowed uses of the parameter variable:
//
//   - applied directly:               (f x)      — but only to a DATA result:
//     an application whose result type still contains a function is a
//     capability-derived closure, and treating it as data would let
//     `(f 1)` of a curried capability escape inside the partial application
//   - projected and applied:          ((. net fetch) x)   — same result rule
//   - passed to itself at the SAME parameter position (recursive plumbing)
//   - passed, whole, to a callee parameter that is itself confined
//   - used inside a closure that is passed to a confined callee position:
//     a confined callee only invokes the closure during the call and never
//     keeps it, so uses inside are as safe as uses outside (the wrapper
//     idiom: (map (fn [u] ((. net fetch) u)) urls))
//
// THE LAST THREE ARE GATED ON THE CALL BEING COMPLETE (SPEC §6.2). An
// incomplete application does not invoke the callee at all: it builds a
// closure retaining every argument already supplied — the capability among
// them, or a blessed lambda that captures it — and that closure outlives the
// call. `confined` says what a callee does WHEN INVOKED and therefore says
// nothing about a partial application of it, so a `confined` position is not
// permission to RETAIN. This is the direct-application rule above — a partial
// application of a curried capability is a closure derived from it — applied
// to the CALLEE rather than to the capability.
//
// Everything else escapes: returned bare, stored in a constructor, record,
// or let-binding, projected without application, or captured inside an
// inner lambda that is NOT passed to a confined position (conservative:
// the closure might outlive the call).
//
// Like totality, verdicts compose bottom-up with no extra machinery:
// callees are content hashes, so cycles are impossible and their verdicts
// are already in metadata. The verdict is a label, never a rejection —
// leaky code is admitted and branded, matching the guarantee philosophy.

// confinementOf returns one verdict per parameter: "confined" | "escapes"
// for higher-order params, "" for first-order params (nothing to leak).
func confinementOf(st *Store, d *Def) []string {
	if d.K != "func" {
		return nil
	}
	paramTys, cur := analysedParams(d)
	out := make([]string, len(paramTys))
	for i, pt := range paramTys {
		if !tyHasFun(pt) {
			continue
		}
		// The param bound by lam i sits at de Bruijn index nparams-1-i
		// inside the innermost body.
		w := &escapeWalker{st: st, selfPos: i, nparams: len(paramTys), paramTy: pt}
		if w.confined(cur, len(paramTys)-1-i, false) {
			out[i] = "confined"
		} else {
			out[i] = "escapes"
		}
	}
	return out
}

// analysedParams returns the ANALYSED parameters of a definition — the
// leading `lam` spine of its body — and the term beneath them. SPEC §6.2
// fixes this as the basis rather than the declared parameter list, and the
// reason is identity: a verdict is a fact about the HASH (§8.1), the hashed
// Def carries a type and a body with no parameter count in it, and declared
// arity lives in the per-NAME alias record. One object can be bound under
// names declaring DIFFERENT arities — `[(c R)] (-> Int Int)` returning a
// closure and `[(c R) (y Int)] Int` are one object with one hash — so a
// verdict keyed on the declared list would not be a function of the hash.
//
// It is one function because two callers need the same answer: confinementOf
// derives the verdict vector from it, and callComplete derives the completeness
// threshold from it. A second hand-written spine walk could disagree with the
// first without either being wrong where it was written.
func analysedParams(d *Def) ([]*Ty, *Term) {
	var paramTys []*Ty
	cur := d.Body
	for cur != nil && cur.K == "lam" {
		paramTys = append(paramTys, cur.Ty)
		cur = cur.A
	}
	return paramTys, cur
}

type escapeWalker struct {
	st      *Store
	selfPos int // the parameter position under analysis, for self-calls
	nparams int // analysed arity of the definition under analysis, for self-calls
	paramTy *Ty // declared type of the parameter under analysis
}

// appliedToData reports whether applying a value of type t to n arguments
// yields a result free of function types. If it does not — a partial
// application of a curried capability, or a capability whose result is
// itself function-valued — the result is a closure DERIVED from the
// capability, and letting it flow as data would smuggle the capability out.
// A type variable in result position counts as data: what a callee's caller
// instantiates it with is that caller's closure to analyze.
func appliedToData(t *Ty, n int) bool {
	for i := 0; i < n; i++ {
		if t == nil || t.K != "fun" {
			return false // over-application of a non-function: malformed, be conservative
		}
		t = t.B
	}
	return t != nil && !tyHasFun(t)
}

// fieldTy resolves a record field's type on the parameter under analysis.
func (w *escapeWalker) fieldTy(name string) *Ty {
	if w.paramTy == nil || w.paramTy.K != "record" {
		return nil
	}
	for i, n := range w.paramTy.Names {
		if n == name {
			return &w.paramTy.Args[i]
		}
	}
	return nil
}

// confinedClosure checks a lambda that a confined callee position will
// invoke but never keep: uses of the capability inside it are as safe as
// uses outside, so the walk resumes with inLam reset. The body walk still
// catches every smuggling route — returning the capability bare, wrapping
// it in a further (unblessed) lambda, or escaping a partial application.
func (w *escapeWalker) confinedClosure(t *Term, idx int) bool {
	for t != nil && t.K == "lam" {
		idx++
		t = t.A
	}
	return w.confined(t, idx, false)
}

// confined reports whether the variable at de Bruijn index idx is confined
// within t. inLam is true once we are under a binder introduced by an inner
// lambda — capability use inside a closure is conservatively an escape.
func (w *escapeWalker) confined(t *Term, idx int, inLam bool) bool {
	if t == nil {
		return true
	}
	switch t.K {
	case "var":
		// A bare occurrence that no allowed pattern intercepted.
		return t.Idx != idx
	case "field":
		// A PROJECTION OF A VALUE-TYPED FIELD IS DATA, not authority.
		//
		// "Projected without application escapes" is correct for a
		// function-typed field: holding `fetch` unapplied IS holding the
		// authority, and applying it is what bounds its lifetime to the call.
		// That reasoning does not transfer to `(. caps secret) : Str`, which
		// can never be applied and grants nothing to whoever holds it.
		//
		// Without this, EVERY use of a required value (#126) was reported as an
		// escape and `oath build` refused to hand the program the real world —
		// the analysis was modelling capability records as all-functions, which
		// they were until a value-typed field existed.
		//
		// `!inLam` for the same reason project-and-apply requires it: a closure
		// mentioning the field captures the whole RECORD, and the record still
		// holds authorities.
		if !inLam && t.A != nil && t.A.K == "var" && t.A.Idx == idx && !tyHasFun(w.fieldTy(t.Op)) {
			return true
		}
		return w.confined(t.A, idx, inLam)
	case "app":
		head, args := unwindApp(t)
		headOK := false
		switch {
		case head.K == "var" && head.Idx == idx:
			// (f x ...) — direct application of the parameter, provided the
			// result is data (no partial application escapes).
			headOK = !inLam && appliedToData(w.paramTy, len(args))
		case head.K == "field" && head.A != nil && head.A.K == "var" && head.A.Idx == idx:
			// ((. net fetch) x ...) — project-and-apply, same result rule.
			headOK = !inLam && appliedToData(w.fieldTy(head.Op), len(args))
		}
		if !headOK {
			if head.K == "ref" || head.K == "self" {
				// Whole-parameter pass-through: allowed only into positions
				// known to confine, and only when the call is COMPLETE. A
				// LAMBDA passed into a confined position of a complete call is
				// invoked during the call and never kept, so capability use
				// inside it resumes the normal (non-inLam) rules; in an
				// INCOMPLETE call the callee is not invoked at all, so that
				// justification is false and the closure is retained.
				//
				// An incomplete call falls through to the default arm, which
				// walks the argument under the ordinary rules — a bare
				// occurrence is then a bare occurrence and a lambda is an
				// unblessed one, which is exactly the conservative reading.
				complete := w.callComplete(head, len(args))
				for j, a := range args {
					switch {
					case a.K == "var" && a.Idx == idx:
						if inLam || !complete || !w.calleeConfines(head, j) {
							return false
						}
					case a.K == "lam" && !inLam && complete && w.calleeConfines(head, j):
						if !w.confinedClosure(a, idx) {
							return false
						}
					default:
						if !w.confined(a, idx, inLam) {
							return false
						}
					}
				}
				return true
			}
			if !w.confined(head, idx, inLam) {
				return false
			}
		}
		for _, a := range args {
			if !w.confined(a, idx, inLam) {
				return false
			}
		}
		return true
	case "lam":
		return w.confined(t.A, idx+1, true)
	case "let":
		return w.confined(t.A, idx, inLam) && w.confined(t.B, idx+1, inLam)
	case "match":
		if !w.confined(t.A, idx, inLam) {
			return false
		}
		d, err := w.st.GetDef(t.Hash)
		if err != nil {
			return false
		}
		for i := range t.Arms {
			if !w.confined(&t.Arms[i], idx+len(d.Ctors[i]), inLam) {
				return false
			}
		}
		return true
	default:
		if !w.confined(t.A, idx, inLam) || !w.confined(t.B, idx, inLam) || !w.confined(t.C, idx, inLam) {
			return false
		}
		for i := range t.Args {
			if !w.confined(&t.Args[i], idx, inLam) {
				return false
			}
		}
		return true
	}
}

// callComplete reports whether an application of the given ref/self head to
// nargs arguments INVOKES the callee, rather than building a closure that
// retains them. Complete means supplying at least as many arguments as the
// callee has ANALYSED parameters (over-application is complete: the extra
// arguments apply to whatever the invocation returns).
//
// A callee whose arity cannot be established is NOT complete — the same
// conservative direction §6.1 takes for a missing termination verdict, and
// the same one calleeConfines takes for missing metadata.
func (w *escapeWalker) callComplete(head *Term, nargs int) bool {
	if head.K == "self" {
		// The definition under analysis; its spine is already known.
		return nargs >= w.nparams
	}
	d, err := w.st.GetDef(head.Hash)
	if err != nil || d.K != "func" {
		return false
	}
	params, _ := analysedParams(d)
	return nargs >= len(params)
}

// calleeConfines reports whether passing the whole parameter into argument
// position j of the given ref/self head is safe.
func (w *escapeWalker) calleeConfines(head *Term, j int) bool {
	if head.K == "self" {
		// Recursive plumbing: same position is the fixed point we are
		// currently establishing; any other position is not yet known.
		return j == w.selfPos
	}
	m, err := w.st.GetMeta(head.Hash)
	if err != nil || j >= len(m.Confinement) {
		return false
	}
	return m.Confinement[j] == "confined"
}

// unwindApp flattens an application chain into head and in-order arguments.
func unwindApp(t *Term) (*Term, []*Term) {
	var args []*Term
	cur := t
	for cur.K == "app" {
		args = append([]*Term{cur.B}, args...)
		cur = cur.A
	}
	return cur, args
}
