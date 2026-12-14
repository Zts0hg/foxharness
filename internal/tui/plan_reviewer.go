package tui

import (
	"context"

	"github.com/Zts0hg/foxharness/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

type planReviewRequest struct {
	request  app.PlanReviewRequest
	reply    chan planReviewResult
	lifetime interactionLifetime
}

type planReviewResult struct {
	response  app.PlanReviewResponse
	cancelled bool
}

// PlanReviewer bridges synchronous submit_plan execution to Bubble Tea.
type PlanReviewer struct {
	requests chan planReviewRequest
}

// NewPlanReviewer creates an interactive plan reviewer request channel.
func NewPlanReviewer() *PlanReviewer {
	return &PlanReviewer{requests: make(chan planReviewRequest)}
}

// Requests exposes incoming plan review requests to the TUI event loop.
func (r *PlanReviewer) Requests() <-chan planReviewRequest {
	return r.requests
}

// ReviewPlan blocks until the TUI approves, continues planning, or cancels.
func (r *PlanReviewer) ReviewPlan(ctx context.Context, request app.PlanReviewRequest) (app.PlanReviewResponse, error) {
	ctx, finish := context.WithCancel(ctx)
	defer finish()
	reply := make(chan planReviewResult, 1)
	req := planReviewRequest{request: request, reply: reply, lifetime: ctx.Done()}
	select {
	case r.requests <- req:
	case <-ctx.Done():
		return app.PlanReviewResponse{}, ctx.Err()
	}

	select {
	case result := <-reply:
		if result.cancelled {
			return app.PlanReviewResponse{CorrelationID: request.Correlation.ID}, app.ErrPlanReviewCancelled
		}
		return result.response, nil
	case <-ctx.Done():
		return app.PlanReviewResponse{}, ctx.Err()
	}
}

var _ app.PlanReviewPort = (*PlanReviewer)(nil)

type planReviewMsg struct {
	req planReviewRequest
}

func listenForPlanReview(ctx context.Context, reviewer *PlanReviewer) tea.Cmd {
	if reviewer == nil {
		return nil
	}
	return func() tea.Msg {
		select {
		case req := <-reviewer.Requests():
			return planReviewMsg{req: req}
		case <-ctx.Done():
			return nil
		}
	}
}
