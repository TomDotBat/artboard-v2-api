package events

type ChunkUpdateEvent struct {
	Event string `json:"event"`
	X     uint16 `json:"x"`
	Y     uint16 `json:"y"`
}
