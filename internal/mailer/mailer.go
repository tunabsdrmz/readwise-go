package mailer

import "readwise-go/internal/types"

type Mailer interface {
	SendInsights(ins []*types.DailyInsight, u *types.User) error
}