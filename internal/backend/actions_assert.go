package backend

import "github.com/evertonbazu/whats4/internal/model"

// The real backend implements M3's message actions (reply, react, pin,
// delete for me, delete for everyone, message info).
var _ model.MessageActions = (*Backend)(nil)
