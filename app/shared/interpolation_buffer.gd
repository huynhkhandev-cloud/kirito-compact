class_name InterpolationBuffer
extends RefCounted
## Time-stamped positions for a remote entity, sampled in the past for smooth motion.

const MAX_SAMPLES: int = 32

var _times: PackedInt64Array = PackedInt64Array()
var _points: PackedVector2Array = PackedVector2Array()


func push(time_ms: int, pos: Vector2) -> void:
	if not _times.is_empty():
		var last: int = _times.size() - 1
		if time_ms == _times[last]:
			_points[last] = pos
			return
		if time_ms < _times[last]:
			return
	_times.append(time_ms)
	_points.append(pos)
	if _times.size() > MAX_SAMPLES:
		_times.remove_at(0)
		_points.remove_at(0)


func is_empty() -> bool:
	return _times.is_empty()


## Linear interpolation; clamps to the first/last sample outside the buffered range.
func sample(time_ms: int) -> Vector2:
	if _times.is_empty():
		return Vector2.ZERO
	if time_ms <= _times[0]:
		return _points[0]
	for i: int in range(1, _times.size()):
		if time_ms <= _times[i]:
			var t: float = float(time_ms - _times[i - 1]) / float(_times[i] - _times[i - 1])
			return _points[i - 1].lerp(_points[i], t)
	return _points[_points.size() - 1]
