package repository

import (
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestBuildReferralWhereEscapesKeywordAndBoundsTime(t *testing.T) {
	filters := usagestats.ReferralStatsFilter{
		StartTime: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
		Keyword:   `  张%_经理\  `,
	}
	conditions, args := buildReferralWhere(filters)
	require.Len(t, args, 3)
	require.Equal(t, filters.StartTime, args[0])
	require.Equal(t, filters.EndTime, args[1])
	require.Equal(t, `%张\%\_经理\\%`, args[2])
	require.Len(t, conditions, 3)
	require.Contains(t, conditions[0], "ul.created_at >= $1")
	require.Contains(t, conditions[1], "ul.created_at < $2")
	require.Contains(t, conditions[2], "ILIKE $3 ESCAPE")
}

func TestBuildReferralWhereUnassignedAndExactNote(t *testing.T) {
	base := usagestats.ReferralStatsFilter{
		StartTime: time.Now(), EndTime: time.Now().Add(time.Hour),
		Unassigned: true,
	}
	conditions, _ := buildReferralWhere(base)
	require.True(t, strings.Contains(conditions[len(conditions)-1], "NULLIF(BTRIM(u.notes), '') IS NULL"))

	base.Unassigned = false
	base.Note = "张经理"
	conditions, args := buildReferralWhere(base)
	require.Contains(t, conditions[len(conditions)-1], "BTRIM(u.notes) = $3")
	require.Equal(t, "张经理", args[2])
}
