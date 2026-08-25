package hallcall

import (
	"strconv"
	"time"
)

const dedupWindow = 30 * time.Second

func (s *Service) dedupKey(buildingID string, floor int, direction string) string {
	return buildingID + "|" + strconv.Itoa(floor) + "|" + direction
}
