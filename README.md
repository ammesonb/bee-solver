# Spelling Bee solver
A solver written in Go for the New York Times spelling bee, or similar word games.

Provide a word list (the official one is not available, but [spelling bee finder](https://spellingbeefinder.com/words.js) or [this project](https://github.com/dwyl/english-words)) have lists that are likely close.
Run the solver and provide the letters for your puzzle, and see the eligible words!

## Parameters
| Name | Description | Default | Required |
| ---- | ----------- | ------- | -------- |
| --words | A file containing words, one per line | None | If `--load` is not provided |
| --load  | A file containing the analyzed word structure from a previous run | None | If `--words is not provided` |
| --save  | Save the analyzed word structure to the provided file | `false` | No |
| --min-length | The minimum length to return | `4` | No |
| --max-length | The maximum length to return | None | No |
| --sort-alpha | Sort alphabetically (default) | `true` | No |
| --sort-length | Sort output by word length | None | No |
| --profile | Print time spent analyzing/loading and solving | `false` | No |

## Technical Design
This solver uses a combination of a trie data structure combined with a conversion from letters to a 32-bit mask.
The bitmask provides quick pruning of ineligible combinations, since it determines if there is any possible eligible letter descending from the current prefix.
Therefore, we do not need to enumerate every possible combination since at each point we can determine which, if any, descendants match the current constraints.

Serialization is also quite trivial, since each node in the trie is purely defined by the OR'ed combination of letters contained in its direct descendants.
Loading is a simple matter of checking which index is set in the mask, which also determines the letter that descendant represents.
(E.g. "MEET" vs "MEAT" are represented as `M -> E -> [EA] -> T`, so the second node `E` has bits at index 0 and 4 set).
A future optimization could be to re-use common endings, but performance is already sufficient and the overhead is minimal, whereas complexity of identifying converging endings is high so not worth it currently.
