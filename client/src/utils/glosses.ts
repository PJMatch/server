/**
 * Turns a comma separated gloss list typed by the user into an ordered list of glosses,
 * using the same format as the sentences dataset.
 *
 * Each gloss is trimmed, inner whitespace is collapsed, it is uppercased, and empty
 * entries (e.g. from a trailing comma) are dropped.
 *
 * @example parseGlosses("wczoraj,szkoła , nie-było,") // ["WCZORAJ", "SZKOŁA", "NIE-BYŁO"]
 */
export function parseGlosses(text: string): string[] {
  return text
    .split(",")
    .map((gloss) => gloss.replace(/\s+/g, " ").trim().toUpperCase())
    .filter((gloss) => gloss.length > 0);
}
