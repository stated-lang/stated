# Checkpoint 14 execution evidence

The automated suite asserts one `greater_than` event per successful guard, exact selected accumulator contributions and traversals, absence of unselected definition activation, prepared-result source/activation provenance, and eager selected-branch preparation. It covers equality choosing `Otherwise`, false-path skipped overflow, true-path overflow including empty input, enclosing-preparation overflow before the guard, zero-step preflight rejection, budget failure without a result, and a clean subsequent run.

The source-definition test compiles a one-sequence ordinary definition whose count and sum preparations feed the guard. Opposite inputs select opposite alternatives. Recompiling after changing only the true alternative preserves the definition identity, signature, guard, and false strategy while changing the true result.
