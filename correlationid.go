package correlationid

import (
	"context"

	"github.com/google/uuid"

	policy "github.com/wso2/api-platform/sdk/core/policy/v1alpha2"
)

const (
	headerCorrelationID      = "x-correlation-id"
	metadataKeyCorrelationID = "correlationid:id"
)

// CorrelationIDPolicy ensures every request and response carries an X-Correlation-Id header.
// If the incoming request already has the header its value is preserved; otherwise a new
// UUID v4 is generated. The same value is echoed back on the response.
type CorrelationIDPolicy struct{}

var ins = &CorrelationIDPolicy{}

// GetPolicy is the v1alpha2 factory entry point.
func GetPolicy(
	metadata policy.PolicyMetadata,
	params map[string]interface{},
) (policy.Policy, error) {
	return ins, nil
}

func (p *CorrelationIDPolicy) Mode() policy.ProcessingMode {
	return policy.ProcessingMode{
		RequestHeaderMode:  policy.HeaderModeProcess,
		RequestBodyMode:    policy.BodyModeSkip,
		ResponseHeaderMode: policy.HeaderModeProcess,
		ResponseBodyMode:   policy.BodyModeSkip,
	}
}

// OnRequestHeaders preserves an existing X-Correlation-Id or generates a new UUID v4,
// forwards it to the upstream backend, and stashes it in SharedContext for the response phase.
func (p *CorrelationIDPolicy) OnRequestHeaders(ctx context.Context, reqCtx *policy.RequestHeaderContext, params map[string]interface{}) policy.RequestHeaderAction {
	correlationID := ""
	if ids := reqCtx.Headers.Get(headerCorrelationID); len(ids) > 0 && ids[0] != "" {
		correlationID = ids[0]
	} else {
		correlationID = generateUUID()
	}

	if reqCtx.SharedContext != nil {
		if reqCtx.SharedContext.Metadata == nil {
			reqCtx.SharedContext.Metadata = make(map[string]interface{})
		}
		reqCtx.SharedContext.Metadata[metadataKeyCorrelationID] = correlationID
	}

	return policy.UpstreamRequestHeaderModifications{
		HeadersToSet: map[string]string{
			headerCorrelationID: correlationID,
		},
	}
}

// OnResponseHeaders echoes the correlation ID (captured during the request phase) back to the caller.
func (p *CorrelationIDPolicy) OnResponseHeaders(ctx context.Context, respCtx *policy.ResponseHeaderContext, params map[string]interface{}) policy.ResponseHeaderAction {
	if respCtx.SharedContext == nil {
		return policy.DownstreamResponseHeaderModifications{}
	}

	correlationID, ok := respCtx.SharedContext.Metadata[metadataKeyCorrelationID].(string)
	if !ok || correlationID == "" {
		return policy.DownstreamResponseHeaderModifications{}
	}

	return policy.DownstreamResponseHeaderModifications{
		HeadersToSet: map[string]string{
			headerCorrelationID: correlationID,
		},
	}
}

func generateUUID() string {
	return uuid.NewString()
}
