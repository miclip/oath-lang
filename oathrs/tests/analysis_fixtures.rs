//! SPEC §6.1 and §6.2 over the WHOLE conformance corpus, checked against
//! `fixtures/analyses/*.json` — which §10 names as the witness for obligation 4,
//! "Termination and confinement verdicts match." BOTH halves of that sentence
//! are checked here, over one elaboration of one corpus, because they share a
//! basis: §6's ANALYSED PARAMETERS. A change to that basis moves both verdicts,
//! and a suite watching only one of them would report the other clean.
//!
//! WHY THIS EXISTS SEPARATELY FROM THE UNIT WITNESSES IN `analyze.rs`. Those pin
//! each SENTENCE of §6.2 on a minimal body, with a control per rule; they say
//! nothing about the corpus. This says the opposite thing: that the rules, as
//! implemented, reproduce every recorded verdict over every definition two
//! kernels are required to agree on. Neither subsumes the other — a checker that
//! allowed one extra form would pass the sentence-level tests whose controls it
//! does not touch, and a checker rewritten around the corpus would pass this one
//! while allowing forms the corpus never exercises.
//!
//! WHAT IT DELIBERATELY DOES NOT DO: it does not run properties, mutation
//! scoring or the solver. `confinement_of` is a pure function of the store, so
//! the verdict vector is reachable without any of that — which is what makes a
//! corpus-wide check cost seconds instead of the ten minutes `oathrs analyze`
//! needs to produce the same field.
//!
//! FAILS IF: any definition's confinement vector differs from its fixture in
//! CONTENTS or in LENGTH (§6.2: "one entry is always present per analysed
//! parameter", and the length is the `lam`-spine length, not a declared arity).

use oathrs::analyze::confinement_of;
#[cfg(feature = "prove")]
use oathrs::analyze::termination;
use oathrs::elaborate::elaborate_corpus;
use oathrs::hash::sha256_hex;
use oathrs::ir::{canonical_bytes, Def};
#[cfg(feature = "prove")]
use std::collections::HashSet;
use std::fs;
use std::path::{Path, PathBuf};

const ROOT: &str = concat!(env!("CARGO_MANIFEST_DIR"), "/..");

/// The corpus is `examples/*.oath` PLUS `apps/*/*.oath`; a check that reads only
/// one of them reports a clean sweep over a population smaller than the one §10
/// names.
fn corpus_files() -> Vec<(String, String)> {
    let mut paths: Vec<PathBuf> = Vec::new();
    let examples = Path::new(ROOT).join("examples");
    for e in fs::read_dir(&examples).expect("examples/ is committed and must be readable") {
        let p = e.expect("readable dir entry").path();
        if p.extension().map(|x| x == "oath").unwrap_or(false) {
            paths.push(p);
        }
    }
    let apps = Path::new(ROOT).join("apps");
    for e in fs::read_dir(&apps).expect("apps/ is committed and must be readable") {
        let d = e.expect("readable dir entry").path();
        if d.is_dir() {
            for f in fs::read_dir(&d).expect("readable app dir") {
                let p = f.expect("readable dir entry").path();
                if p.extension().map(|x| x == "oath").unwrap_or(false) {
                    paths.push(p);
                }
            }
        }
    }
    assert!(!paths.is_empty(), "no corpus sources found under {ROOT}");
    paths.sort();
    paths
        .into_iter()
        .map(|p| {
            let text = fs::read_to_string(&p)
                .unwrap_or_else(|e| panic!("{}: {e}", p.display()));
            (p.file_name().unwrap().to_string_lossy().into_owned(), text)
        })
        .collect()
}

/// `fixtures/analyses/<name>.json`, read for its `confinement` array alone. The
/// file is a flat object with one array of strings, so it is parsed directly
/// rather than through a JSON dependency the kernel does not have. Returns
/// `None` when the key is absent, which is how the fixtures spell "no analysed
/// parameters" (`to_json` omits an empty vector).
fn fixture_confinement(name: &str) -> Option<Vec<String>> {
    let path = Path::new(ROOT).join("fixtures/analyses").join(format!("{name}.json"));
    let text = fs::read_to_string(&path).unwrap_or_else(|e| {
        panic!("fixtures/analyses/{name}.json is committed and must be readable: {e}")
    });
    let at = text.find("\"confinement\"")?;
    let open = text[at..].find('[').expect("confinement value is an array") + at;
    let close = text[open..].find(']').expect("confinement array is closed") + open;
    // Every element is a quoted string, `""` included, so splitting on ',' and
    // stripping the quotes keeps the EMPTY entries that §6.2 requires to be
    // present. Dropping them would make the vector length unobservable, which is
    // half of what this test exists to compare.
    Some(
        text[open + 1..close]
            .split(',')
            .map(|s| s.trim().trim_matches('"').to_string())
            .collect(),
    )
}

#[test]
fn every_definitions_confinement_vector_matches_its_fixture() {
    let store = elaborate_corpus(&corpus_files()).expect("the corpus must elaborate");
    let mut checked = 0usize;
    let mut with_a_verdict = 0usize;
    let mut mismatches: Vec<String> = Vec::new();

    for (name, def) in store.def_by_name.iter() {
        if matches!(def, Def::Data { .. }) {
            // `analyze` emits no confinement for a datatype; §6.2 is about
            // function parameters.
            continue;
        }
        let hash = sha256_hex(&canonical_bytes(def));
        let got = confinement_of(&store, &hash);
        let want = fixture_confinement(name);
        checked += 1;
        if got.iter().any(|s| !s.is_empty()) {
            with_a_verdict += 1;
        }
        let want_vec: Vec<String> = match want {
            Some(v) => v,
            None => Vec::new(),
        };
        if got != want_vec {
            mismatches.push(format!("{name}: fixture {want_vec:?} but computed {got:?}"));
        }
    }

    // The COUNT assertions are not decoration: without them a corpus that failed
    // to elaborate most of its definitions, or a fixture reader that silently
    // returned `None` for every name, would report a clean sweep. 278 analyses
    // are committed; the datatypes among them carry no confinement field.
    assert!(checked > 200, "only {checked} function definitions reached the check");
    assert!(
        with_a_verdict >= 25,
        "only {with_a_verdict} definitions had a NON-EMPTY verdict; a checker that \
         analysed nothing would also report zero mismatches"
    );
    assert!(mismatches.is_empty(), "confinement disagreements:\n  {}", mismatches.join("\n  "));
}

/// `fixtures/analyses/<name>.json`, read for its `termination` value. The field
/// is always present for a function (`to_json` emits it unconditionally), so an
/// absent key is a fixture defect rather than a spelling of "no verdict" — which
/// is why this returns a `String` where the confinement reader returns an
/// `Option`.
fn fixture_termination(name: &str) -> String {
    let path = Path::new(ROOT).join("fixtures/analyses").join(format!("{name}.json"));
    let text = fs::read_to_string(&path).unwrap_or_else(|e| {
        panic!("fixtures/analyses/{name}.json is committed and must be readable: {e}")
    });
    let key = "\"termination\": \"";
    let at = text
        .find(key)
        .unwrap_or_else(|| panic!("fixtures/analyses/{name}.json carries no termination verdict"));
    let rest = &text[at + key.len()..];
    rest[..rest.find('"').expect("termination value is a quoted string")].to_string()
}

/// The §6.1 half of §10 obligation 4. §6.1's arity is the ANALYSED one (§6), and
/// it is both the WIDTH of every relation and the POSITION SET the lexicographic
/// search ranges over, so a kernel that miscomputed it would under-report
/// `structural` here.
///
/// WHAT IT CANNOT SEE, stated because the count assertion below looks like
/// coverage and is not: in this corpus no definition's body is a closure, so
/// every declared parameter list and every `lam` spine have equal length. This
/// check is therefore green against a kernel taking its arity from either
/// source. The basis itself is witnessed by the purpose-built probes in
/// `analyze.rs`'s `spec_6_analysed_params`; what this adds is that the rules, as
/// implemented, still reproduce every RECORDED verdict.
///
/// REQUIRES THE SOLVER HOST, and that is §6.1.1's own rule rather than a test
/// convenience: "A kernel with no solver host available takes the conservative
/// branch (no `measure` verdict)." Without the `prove` feature every
/// `measure`-total definition reads `unknown`, and so does every definition
/// referencing one, so the recorded verdicts are not the obligation a
/// solverless build carries. The confinement half above is solver-free and runs
/// in both builds.
///
/// FAILS IF: any definition's termination verdict differs from its fixture.
#[cfg(feature = "prove")]
#[test]
fn every_definitions_termination_verdict_matches_its_fixture() {
    let store = elaborate_corpus(&corpus_files()).expect("the corpus must elaborate");
    let mut checked = 0usize;
    let mut total = 0usize;
    let mut mismatches: Vec<String> = Vec::new();

    for (name, def) in store.def_by_name.iter() {
        if matches!(def, Def::Data { .. }) {
            continue;
        }
        let hash = sha256_hex(&canonical_bytes(def));
        let mut visiting = HashSet::new();
        let got = format!("{:?}", termination(&store, &hash, &mut visiting)).to_lowercase();
        let want = fixture_termination(name);
        checked += 1;
        if got != "unknown" {
            total += 1;
        }
        if got != want {
            mismatches.push(format!("{name}: fixture {want} but computed {got}"));
        }
    }

    // COUNT assertions, for the reason the confinement test carries them: a
    // corpus that elaborated almost nothing, or a reader that returned the
    // computed value back to itself, would report a clean sweep. The second
    // bound makes the check discriminate — a checker that answered `unknown`
    // everywhere would agree with no fixture, but one that answered the fixture
    // by accident of an empty population would.
    assert!(checked > 200, "only {checked} function definitions reached the check");
    assert!(
        total > 150,
        "only {total} definitions got a TOTAL verdict; a checker that proved \
         nothing terminating would not be measuring §6.1"
    );
    assert!(mismatches.is_empty(), "termination disagreements:\n  {}", mismatches.join("\n  "));
}
