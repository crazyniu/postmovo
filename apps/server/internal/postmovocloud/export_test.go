package postmovocloud

import "time"

// SetPauses shortens the waits for a post on its way out.
func (c *Cloud) SetPauses(pauses ...time.Duration) { c.pauses = pauses }
