# Changelog

## [1.0.5] - 2026-12-31

Marshal leaves out the fields of a nil embedded pointer, as encoding/json does. It failed for a struct passed by value and allocated the pointer in the caller's struct passed by pointer. The key `<<` and text with U+FEFF are quoted, so the written document reads back. An integer above the range of int64 decodes into uint64.

## [1.0.4] - 2026-12-29

Keep tabs and non-breaking spaces after the indentation of a block scalar. When the first content line sets the indentation, reject wider blank lines before it. A less indented comment can end a block with an explicit indentation.

## [1.0.3] - 2026-12-29

Give a block scalar on the last line of a document that ends without a line break no final break: `a: |` over `  x` with nothing after it is `x`, not `x` and a break. Keep the white space a line holds past the indentation of a block scalar in place of reading the line as empty.

## [1.0.2] - 2026-12-29

Keep blank lines before the first line of a folded scalar and read a surrogate pair of escapes as one character.

## [1.0.1] - 2026-10-18

Handle recursive values, custom converters, and float32 overflow safely.
