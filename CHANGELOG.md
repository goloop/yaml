# Changelog

## [1.0.3] - 2026-12-29

Give a block scalar on the last line of a document that ends without a line break no final break: `a: |` over `  x` with nothing after it is `x`, not `x` and a break. Keep the white space a line holds past the indentation of a block scalar in place of reading the line as empty.

## [1.0.2] - 2026-12-29

Keep blank lines before the first line of a folded scalar and read a surrogate pair of escapes as one character.

## [1.0.1] - 2026-10-18

Handle recursive values, custom converters, and float32 overflow safely.
