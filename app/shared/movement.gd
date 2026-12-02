class_name Movement
extends RefCounted
## Movement rules mirrored from the server (servers/internal/domain/world).
## Both implementations are checked against data/test_vectors/movement.json.

const DIR_MAX: int = 127
const DEFAULT_SPEED: int = 240
const TICK_MS: int = 50


## Converts an analog input vector (-1..1) into a server direction.
static func dir_from_input(v: Vector2) -> Vector2i:
	return Vector2i(
		clampi(roundi(v.x * DIR_MAX), -DIR_MAX, DIR_MAX),
		clampi(roundi(v.y * DIR_MAX), -DIR_MAX, DIR_MAX))


## Same formula, operation order and rounding (half away from zero) as Go.
static func displacement(dir: Vector2i, speed: int, dt_ms: int) -> Vector2i:
	var d: Vector2i = Vector2i(clampi(dir.x, -DIR_MAX, DIR_MAX), clampi(dir.y, -DIR_MAX, DIR_MAX))
	if d == Vector2i.ZERO or speed <= 0 or dt_ms <= 0:
		return Vector2i.ZERO
	var x: float = float(d.x)
	var y: float = float(d.y)
	var length: float = maxf(sqrt(x * x + y * y), float(DIR_MAX))
	var scale: float = float(speed) * float(dt_ms) / 1000.0 / length
	return Vector2i(roundi(x * scale), roundi(y * scale))


static func step(pos: Vector2i, dir: Vector2i, speed: int, dt_ms: int, map_size: Vector2i) -> Vector2i:
	var next: Vector2i = pos + displacement(dir, speed, dt_ms)
	return Vector2i(clampi(next.x, 0, map_size.x), clampi(next.y, 0, map_size.y))
