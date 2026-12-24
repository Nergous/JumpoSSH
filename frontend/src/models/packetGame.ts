// The game for the time a server is away: a packet runs along the wire and jumps over firewalls. Pure
// rules in world units; components/fun/PacketGame.vue draws them and feeds in the time.

export const WORLD = { width: 480, height: 120, playerX: 40, playerSize: 14 } as const
const GRAVITY = 900
const JUMP = 265
const SPEED = { start: 170, max: 340, perSecond: 3 }
/** Longest step that is computed at once: after a pause the packet must not fly through a wall. */
const MAX_STEP = 0.05

export interface Wall {
  x: number
  w: number
  h: number
}

export interface Game {
  /** Height of the packet above the wire. */
  y: number
  vy: number
  speed: number
  distance: number
  walls: Wall[]
  /** Distance until the next wall appears. */
  next: number
  over: boolean
}

export function newGame(): Game {
  return { y: 0, vy: 0, speed: SPEED.start, distance: 0, walls: [], next: 120, over: false }
}

export const score = (g: Game) => Math.floor(g.distance / 10)

export function jump(g: Game) {
  if (g.y === 0 && !g.over) g.vy = JUMP
}

/** Advances the game by `seconds`; `random` gives numbers from 0 to 1. */
export function step(g: Game, seconds: number, random: () => number = Math.random) {
  if (g.over) return
  const dt = Math.min(MAX_STEP, Math.max(0, seconds))
  if (g.y > 0 || g.vy > 0) {
    g.y += g.vy * dt - (GRAVITY * dt * dt) / 2
    g.vy -= GRAVITY * dt
    if (g.y <= 0) g.y = g.vy = 0
  }
  const way = g.speed * dt
  g.distance += way
  g.speed = Math.min(SPEED.max, g.speed + SPEED.perSecond * dt)
  for (const w of g.walls) w.x -= way
  g.walls = g.walls.filter((w) => w.x + w.w > 0)
  g.next -= way
  if (g.next <= 0) {
    g.walls.push({ x: WORLD.width, w: 8 + random() * 10, h: 12 + random() * 12 })
    // Counted in seconds, so there is always time to land and jump again.
    g.next = g.speed * (0.95 + random())
  }
  const { playerX: x, playerSize: size } = WORLD
  g.over = g.walls.some((w) => w.x < x + size - 2 && w.x + w.w > x + 2 && g.y < w.h)
}
