extends TestCase
## Contract test: decode/encode the fixtures written by the Go server tests.

const Proto = preload("res://core/net/protocol.gd")


func _read(name: String) -> PackedByteArray:
	return FileAccess.get_file_as_bytes(data_path("test_vectors/protocol").path_join(name))


func _decode(name: String) -> Proto.ServerMessage:
	var msg: Proto.ServerMessage = Proto.ServerMessage.new()
	assert_eq(msg.from_bytes(_read(name)), Proto.PB_ERR.NO_ERRORS, "%s decode" % name)
	return msg


func test_snapshot() -> void:
	var msg: Proto.ServerMessage = _decode("server_snapshot.bin")
	assert_eq(msg.get_ack_seq(), 7, "ack_seq")
	assert_eq(msg.get_payload_case(), Proto.ServerMessage.PayloadCase.WORLD_SNAPSHOT, "payload case")
	var s: Proto.WorldSnapshot = msg.get_world_snapshot()
	assert_eq([s.get_map_id(), s.get_zone(), s.get_self_id(), s.get_width(), s.get_height(), s.get_tick()],
		[1, 2, 3, 2560, 720, 99], "snapshot fields")
	var ents: Array = s.get_entities()
	assert_eq(ents.size(), 2, "entity count")
	if ents.size() == 2:
		var a: Proto.EntitySpawned = ents[0]
		var b: Proto.EntitySpawned = ents[1]
		assert_eq([a.get_id(), a.get_name(), a.get_race(), a.get_x(), a.get_y()], [1, "Alpha", Proto.Race.HUMAN, -5, 600], "entity 0")
		assert_eq([b.get_id(), b.get_name(), b.get_race(), b.get_x(), b.get_y()], [3, "Bravo", Proto.Race.SAGE, 200, -1], "entity 1")


func test_delta() -> void:
	var d: Proto.StateDelta = _decode("server_delta.bin").get_state_delta()
	assert_eq([d.get_tick(), d.get_last_input_seq()], [100, 42], "delta header")
	var states: Array = d.get_entities()
	assert_eq(states.size(), 2, "state count")
	if states.size() == 2:
		var s0: Proto.EntityState = states[0]
		var s1: Proto.EntityState = states[1]
		assert_eq([s0.get_id(), s0.get_x(), s0.get_y()], [1, -300, 70000], "state 0")
		assert_eq([s1.get_id(), s1.get_x(), s1.get_y()], [3, 0, 5], "state 1 (zero value)")


func test_error_and_auth() -> void:
	var e: Proto.ErrorInfo = _decode("server_error.bin").get_error()
	assert_eq([e.get_code(), e.get_detail()], [Proto.ErrorCode.ZONE_FULL, "full"], "error")
	var a: Proto.AuthResult = _decode("server_auth.bin").get_auth_result()
	assert_eq([a.get_session_token(), a.get_character_name()], ["tok", "Asuna"], "auth")


func test_client_encoding_matches_go() -> void:
	var move: Proto.ClientMessage = Proto.ClientMessage.new()
	move.set_seq(5)
	var m: Proto.MoveInput = move.new_move()
	m.set_input_seq(9)
	m.set_dir_x(-127)
	m.set_dir_y(64)
	assert_eq(move.to_bytes(), _read("client_move.bin"), "move bytes")

	var reg: Proto.ClientMessage = Proto.ClientMessage.new()
	reg.set_seq(1)
	var r: Proto.RegisterRequest = reg.new_register()
	r.set_username("kirito")
	r.set_password("password1")
	r.set_character_name("Kirito")
	r.set_race(Proto.Race.WARRIOR)
	assert_eq(reg.to_bytes(), _read("client_register.bin"), "register bytes")
