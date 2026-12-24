import { expect, it } from 'vitest'
import { jump, newGame, score, step, WORLD } from './packetGame'

/** Repeatable numbers from 0 to 1. */
function numbers(seed: number) {
  return () => (seed = (seed * 16807) % 2147483647) / 2147483647
}

it('can be won for as long as the player pays attention', () => {
  for (let seed = 1; seed <= 20; seed++) {
    const g = newGame()
    const random = numbers(seed)
    for (let i = 0; i < 60 * 90 && !g.over; i++) {
      const wall = g.walls.find((w) => w.x + w.w > WORLD.playerX)
      if (wall && wall.x - WORLD.playerX - WORLD.playerSize < g.speed * 0.16) jump(g)
      step(g, 1 / 60, random)
    }
    expect(g.over, `seed ${seed}`).toBe(false)
    expect(score(g)).toBeGreaterThan(1500)
  }
})

it('ends at a wall, and then nothing moves', () => {
  const g = newGame()
  for (let i = 0; i < 600; i++) step(g, 1 / 60, () => 0.5)
  expect(g.over).toBe(true)
  const at = g.distance
  jump(g)
  step(g, 1)
  expect([g.distance, g.y]).toEqual([at, 0])
})

it('there is no second jump in the air, and a long pause is not caught up with', () => {
  const g = newGame()
  jump(g)
  step(g, 0.02)
  const { vy } = g
  jump(g)
  expect(g.vy).toBe(vy)
  step(g, 60)
  expect(g.distance).toBeLessThan(20)
})
