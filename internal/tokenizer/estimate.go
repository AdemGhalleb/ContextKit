// Package tokenizer estimates context size without a model-specific vocabulary.
package tokenizer

// Estimate uses one token per three UTF-8 bytes, rounded up. Actual model
// tokenizers can differ substantially, especially for code and non-ASCII text.
func Estimate(s string) int { return (len(s) + 2) / 3 }
