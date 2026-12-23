/**
 * The line and column of any offset in one source file. Splitting the file
 * once and searching keeps a file with many findings from being re-read from
 * the top for each of them.
 */
export interface LineIndex {
  /** One-based line and column of a UTF-16 offset. */
  at(offset: number): { line: number; col: number }
}

export function createLineIndex(source: string): LineIndex {
  const starts = [0]
  for (let index = source.indexOf('\n'); index !== -1; index = source.indexOf('\n', index + 1)) {
    starts.push(index + 1)
  }
  return {
    at(offset) {
      const clamped = Math.min(Math.max(offset, 0), source.length)
      let low = 0
      let high = starts.length - 1
      while (low < high) {
        const middle = Math.ceil((low + high) / 2)
        if (starts[middle]! <= clamped) low = middle
        else high = middle - 1
      }
      return { line: low + 1, col: clamped - starts[low]! + 1 }
    },
  }
}
