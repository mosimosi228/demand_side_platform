import { describe, expect, it } from 'vitest'
import { countOn, paintCell, setAll, toggleCell, toggleDay, toggleHour } from './weekHours'

describe('weekHours', () => {
  it('toggles one cell', () => {
    const next = toggleCell(setAll(false), 10)
    expect(next[10]).toBe('1')
    expect(countOn(next)).toBe(1)
    expect(toggleCell(next, 10)[10]).toBe('0')
  })

  it('turns a day off when any hour is on, otherwise on', () => {
    const one = toggleCell(setAll(false), 3)
    const off = toggleDay(one, 0)
    expect(countOn(off.slice(0, 24))).toBe(0)
    const on = toggleDay(off, 0)
    expect(countOn(on.slice(0, 24))).toBe(24)
  })

  it('turns an hour row off when any day is on, otherwise on', () => {
    const one = toggleCell(setAll(false), 5)
    const off = toggleHour(one, 5)
    expect(off[5]).toBe('0')
    expect(off[24 + 5]).toBe('0')
    const on = toggleHour(off, 5)
    expect(on[5]).toBe('1')
    expect(on[6 * 24 + 5]).toBe('1')
    expect(countOn(on)).toBe(7)
  })

  it('paints a cell to a fixed state while dragging', () => {
    const off = setAll(false)
    const on = paintCell(paintCell(off, 4, true), 5, true)
    expect(on.slice(4, 6)).toBe('11')
    expect(paintCell(on, 4, true)[4]).toBe('1')
    expect(paintCell(on, 5, false)[5]).toBe('0')
  })

  it('selects and clears every hour', () => {
    expect(countOn(setAll(true))).toBe(168)
    expect(countOn(setAll(false))).toBe(0)
  })
})
