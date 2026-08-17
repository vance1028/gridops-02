package service

import (
	"fmt"
	"time"

	"ejina-gridops/internal/domain"
)

// stateHook is the piece of bookkeeping a work order gets when it reaches a
// particular state.
type stateHook func(w *domain.WorkOrder, now time.Time)

// stateHooks holds the bookkeeping for the states that have any.
//

var stateHooks = map[domain.WorkOrderState]stateHook{
	domain.StateDispatched: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = fmt.Sprintf("已派单给班组 %s", w.TeamID)
	},
	domain.StateAccepted: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = "班组已接单"
	},
	domain.StateEscalated: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = fmt.Sprintf("特急工单已转派备用班组 %s", w.BackupTeamID)
	},
	domain.StateDataSubmitted: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = "检测数据与处置结论已回传"
	},
	domain.StateReviewed: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = "调度复核通过"
	},
	domain.StateFailed: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = "抢修失败，等待负荷切换"
	},
	domain.StateClosed: func(w *domain.WorkOrder, now time.Time) {
		w.LastMilestone = "已关单"
		if w.CompletedAt == nil {
			t := now
			w.CompletedAt = &t
		}
	},
}

// runStateHook records the milestone for the state the order now holds, if that
// state has one.
func runStateHook(w *domain.WorkOrder, now time.Time) {
	stateHooks[w.State](w, now)
}

// advance moves the work order to target and records the milestone for the state
// it now holds. Every lifecycle step goes through here, so a state that has no
// milestone of its own simply gets none.
func advance(w *domain.WorkOrder, target domain.WorkOrderState, now time.Time) error {
	if err := w.Transition(target); err != nil {
		return err
	}
	runStateHook(w, now)
	return nil
}
