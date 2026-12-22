# Could Rattle warn when a public function's requires clauses admit no inputs?

Changing one bound from `x < 101` to `x < 100` turned a failed proof into a successful `--proved` build. The function still returns 0 and promises 42. The change removed its last admissible input.

This is sound: the postcondition is conditional on both preconditions. My question is whether a reviewer could get a separate diagnostic when the domain becomes empty, especially for a library API with no callers in the current build.

### Minimal reproduction

Linux x86-64, prebuilt toolchain based on [3237c149](https://github.com/anthropics/rattle/commit/3237c1496bb7566637d2bacf51c67d8c984d4e56). In a fresh directory, create `src/main.rt`:

```rust
#[total]
pub fn answer(x: u32) -> u32
    requires lower { 100 ≤ x }
    requires upper { x < 100 }
    ensures { result ≡ 42 }
{
    0
}

fn main() {}
```

The only line in `proofs/Lib.antt` is:

```text
pub from Rattle.core.specs.Lemmas.Auto use auto as default_tactic
```

Run `rattle-run --proved --release --build-only --name vacuity .`. I got exit 0 with no warning about the empty domain. Each clause is satisfiable on its own.

### Controls

I kept the lower bound and postcondition fixed across six builds. The call, when present, is `let _ = answer(100);` in `main`.

| Upper bound | Body | Caller | Observed |
|---|---:|---|---|
| x < 100 | 0 | none | passed |
| x < 101 | 0 | none | failed in answer, counterexample x = 100 |
| x < 100 | 0 | yes | failed in main on the upper precondition |
| x < 101 | 42 | yes | passed |
| x < 100 | 42 | none | passed |
| x < 101 | 42 | none | passed |

The second row rules out the unused function simply being skipped. The third confirms that callers still have to establish the preconditions. The last two show why looking only at failed postconditions would miss an accidentally unusable API even when the implementation returns the promised value.

### Could this be a separate lint or report?

For this example the question is whether there exists a u32 satisfying both clauses. A useful report could distinguish:

- **Empty** — the conjunction is provably impossible. Here, point to both `lower` and `upper`.
- **Inhabited** — a checked witness exists, e.g. 100 after widening the bound.
- **Unknown** — neither result was established within the supported fragment or budget.

A first version could be limited to integer arguments and linear inequalities. Intentionally impossible interfaces could opt out. An inhabited domain alone says nothing about whether real callers reach it or whether the postcondition is strong enough.

1. Does an existing Rattle or AnTT artifact expose the argument ranges and named preconditions together, so a tool could check their conjunction without re-parsing the source?
2. Can I generate an independent witness obligation or a proof of emptiness from that artifact, outside the function's assumed preconditions?
3. Would a change from a witnessed domain to a provably empty one be useful in a verification coverage diff (#355)? For #90, an empty **old** domain also makes both refinement obligations vacuous.

Related: #1572 discusses whether generated contracts exclude real defects. Here the contract excludes every possible input.
