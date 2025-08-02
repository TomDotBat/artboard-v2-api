package events

import (
	"artboard-v2/api/responses"
)

type BoardUpdateEvent struct {
	Event string                        `json:"event"`
	Board *responses.ActiveBoardPayload `json:"board"`
}
