package dash0

import (
	"context"
	"fmt"
	"net/http"
)

// TriggerAutoMergeEvaluation starts an AutoMerge evaluation of the current head commit of pull request number pullRequestNumber in the repository and returns its ID at once.
// Poll [Client.GetAutoMergeEvaluation] until the evaluation's status is no longer running.
// While an evaluation of the head commit is running, the server may answer with that evaluation's ID instead of starting another.
//
// The request is a POST, so the client does not resend it after a 429, a 5xx, or a transport error.
// Over the repository's manual evaluation limit, the error is an [*APIError] for which [IsRateLimited] reports true, with [APIError.RetryAfter] set.
// When the API answers 409 because no evaluation can start, [IsConflict] reports true, and [IsAutoMergeDisabled] tells when AutoMerge is off for the organization.
// After a 500 or a 503, [IsServerError] reports true, and the caller decides whether to retry.
// The API documents a 503 as evaluations not being available in the region, which retrying does not change.
func (c *client) TriggerAutoMergeEvaluation(ctx context.Context, repositoryID string, pullRequestNumber int32) (*TriggerAutoMergeEvaluationResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if repositoryID == "" {
		return nil, fmt.Errorf("dash0: repository ID is required")
	}
	if pullRequestNumber < 1 {
		return nil, fmt.Errorf("dash0: pull request number must be at least 1, got %d", pullRequestNumber)
	}
	resp, err := c.inner.PostApiDarkplaneRepositoriesRepositoryIdPullRequestsNumberEvaluationsWithResponse(ctx, repositoryID, pullRequestNumber)
	if err != nil {
		return nil, fmt.Errorf("dash0: trigger AutoMerge evaluation failed: %w", err)
	}
	if resp.StatusCode() != http.StatusAccepted {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON202 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON202, nil
}

// GetAutoMergeEvaluation retrieves an AutoMerge evaluation and the feedback recorded against it.
// The evaluation's spec carries the evaluated commit, its status, its outcome, the mode it ran in, what it did on the pull request, and, when it approved but took no action, why.
func (c *client) GetAutoMergeEvaluation(ctx context.Context, evaluationID string) (*GetAutoMergeEvaluationResponse, error) {
	if err := c.requireAPI(); err != nil {
		return nil, err
	}
	if evaluationID == "" {
		return nil, fmt.Errorf("dash0: evaluation ID is required")
	}
	resp, err := c.inner.GetApiDarkplaneEvaluationsEvaluationIdWithResponse(ctx, evaluationID)
	if err != nil {
		return nil, fmt.Errorf("dash0: get AutoMerge evaluation failed: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, newAPIErrorWithBody(resp.HTTPResponse, resp.Body)
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("dash0: unexpected nil response")
	}
	return resp.JSON200, nil
}
