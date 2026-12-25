package core

// CheckerLimits sets independent per-checker budgets. Zero disables a limit.
// Set these in Go, never via tsconfig. Use a single-threaded program and
// discard it after recovering a limit panic.
type CheckerLimits struct {
	MaxTypes             int // Types, synthesized symbols and instantiations combined.
	MaxTypeElements      int // Mapped members and elements of expanded type lists.
	MaxLiteralBytes      int // Per constant or template expansion.
	MaxTotalLiteralBytes int // Across all expansions.
}
