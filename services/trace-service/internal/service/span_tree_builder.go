package service

import (
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
)

// spanTreeBuilder 跨度树构建器实现
type spanTreeBuilder struct{}

// NewSpanTreeBuilder 创建跨度树构建器
func NewSpanTreeBuilder() SpanTreeBuilder {
	return &spanTreeBuilder{}
}

// BuildSpanTree 构建跨度树
func (b *spanTreeBuilder) BuildSpanTree(spans []model.Span) *response.SpanTreeNode {
	if len(spans) == 0 {
		return nil
	}

	// 构建跨度映射
	spanMap := make(map[string]*model.Span)
	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	// 查找根跨度
	rootSpans := b.FindRootSpans(spans)
	if len(rootSpans) == 0 {
		return nil
	}

	// 从第一个根跨度开始构建树
	rootSpan := rootSpans[0]
	return b.buildNode(&rootSpan, spanMap)
}

// FindRootSpans 查找根跨度
func (b *spanTreeBuilder) FindRootSpans(spans []model.Span) []model.Span {
	var rootSpans []model.Span

	for _, span := range spans {
		// 如果没有父跨度，则为根跨度
		if span.ParentSpanID == nil {
			rootSpans = append(rootSpans, span)
		}
	}

	return rootSpans
}

// BuildChildTree 构建子树
func (b *spanTreeBuilder) BuildChildTree(spans []model.Span, parentSpanID string) []*response.SpanTreeNode {
	// 构建跨度映射
	spanMap := make(map[string]*model.Span)
	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	// 查找所有子跨度
	var childNodes []*response.SpanTreeNode
	for _, span := range spans {
		if span.ParentSpanID != nil && *span.ParentSpanID == parentSpanID {
			node := b.buildNode(&span, spanMap)
			if node != nil {
				childNodes = append(childNodes, node)
			}
		}
	}

	return childNodes
}

// buildNode 构建单个节点
func (b *spanTreeBuilder) buildNode(span *model.Span, spanMap map[string]*model.Span) *response.SpanTreeNode {
	if span == nil {
		return nil
	}

	// 转换跨度为响应格式
	spanResp := &response.SpanResponse{
		SpanID:        span.SpanID,
		TraceID:       span.TraceID,
		ServiceName:   span.ServiceName,
		OperationName: span.OperationName,
		StartTime:     span.StartTime,
		EndTime:       span.EndTime,
		Duration:      span.Duration,
		Status:        span.Status,
		CreatedAt:     span.CreatedAt.Unix(),
		UpdatedAt:     span.UpdatedAt.Unix(),
	}

	if span.ParentSpanID != nil {
		spanResp.ParentSpanID = span.ParentSpanID
	}
	if span.ErrorMessage != nil {
		spanResp.ErrorMessage = span.ErrorMessage
	}
	if span.Tags != nil {
		spanResp.Tags = map[string]interface{}(span.Tags)
	}
	if span.Logs != nil {
		spanResp.Logs = map[string]interface{}(span.Logs)
	}

	// 创建节点
	node := &response.SpanTreeNode{
		Span: spanResp,
	}

	// 递归构建子节点
	var childNodes []*response.SpanTreeNode
	for _, childSpan := range spanMap {
		if childSpan.ParentSpanID != nil && *childSpan.ParentSpanID == span.SpanID {
			childNode := b.buildNode(childSpan, spanMap)
			if childNode != nil {
				childNodes = append(childNodes, childNode)
			}
		}
	}

	// 按开始时间排序子节点
	if len(childNodes) > 1 {
		for i := 0; i < len(childNodes)-1; i++ {
			for j := i + 1; j < len(childNodes); j++ {
				if childNodes[i].Span.StartTime > childNodes[j].Span.StartTime {
					childNodes[i], childNodes[j] = childNodes[j], childNodes[i]
				}
			}
		}
	}

	node.Children = childNodes
	return node
}

// GetSpanDepth 获取跨度深度
func (b *spanTreeBuilder) GetSpanDepth(spans []model.Span, spanID string) int {
	spanMap := make(map[string]*model.Span)
	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	depth := 0
	currentSpan := spanMap[spanID]

	for currentSpan != nil && currentSpan.ParentSpanID != nil {
		parentSpan := spanMap[*currentSpan.ParentSpanID]
		if parentSpan == nil {
			break
		}
		depth++
		currentSpan = parentSpan
	}

	return depth
}

// GetSpanPath 获取跨度路径
func (b *spanTreeBuilder) GetSpanPath(spans []model.Span, spanID string) []string {
	spanMap := make(map[string]*model.Span)
	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	var path []string
	currentSpan := spanMap[spanID]

	for currentSpan != nil {
		path = append([]string{currentSpan.SpanID}, path...)
		if currentSpan.ParentSpanID == nil {
			break
		}
		currentSpan = spanMap[*currentSpan.ParentSpanID]
	}

	return path
}

// GetSpanChildren 获取跨度的所有子跨度
func (b *spanTreeBuilder) GetSpanChildren(spans []model.Span, parentSpanID string) []model.Span {
	var children []model.Span

	for _, span := range spans {
		if span.ParentSpanID != nil && *span.ParentSpanID == parentSpanID {
			children = append(children, span)
		}
	}

	return children
}

// GetSpanLeaves 获取叶子跨度（没有子跨度的跨度）
func (b *spanTreeBuilder) GetSpanLeaves(spans []model.Span) []model.Span {
	spanMap := make(map[string]*model.Span)
	hasChildren := make(map[string]bool)

	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	// 标记有子跨度的跨度
	for _, span := range spans {
		if span.ParentSpanID != nil {
			hasChildren[*span.ParentSpanID] = true
		}
	}

	// 查找叶子跨度
	var leaves []model.Span
	for _, span := range spans {
		if !hasChildren[span.SpanID] {
			leaves = append(leaves, span)
		}
	}

	return leaves
}

// ValidateSpanTree 验证跨度树的完整性
func (b *spanTreeBuilder) ValidateSpanTree(spans []model.Span) map[string][]string {
	issues := make(map[string][]string)
	spanMap := make(map[string]*model.Span)

	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	for _, span := range spans {
		var spanIssues []string

		// 检查父跨度是否存在
		if span.ParentSpanID != nil {
			if _, exists := spanMap[*span.ParentSpanID]; !exists {
				spanIssues = append(spanIssues, "parent span not found")
			}
		}

		// 检查时间逻辑
		if span.EndTime > 0 && span.StartTime > span.EndTime {
			spanIssues = append(spanIssues, "end time before start time")
		}

		// 检查持续时间
		if span.EndTime > 0 && span.Duration > 0 {
			expectedDuration := span.EndTime - span.StartTime
			if span.Duration != expectedDuration {
				spanIssues = append(spanIssues, "duration mismatch")
			}
		}

		// 检查循环引用
		if b.hasCircularReference(spans, span.SpanID) {
			spanIssues = append(spanIssues, "circular reference detected")
		}

		if len(spanIssues) > 0 {
			issues[span.SpanID] = spanIssues
		}
	}

	return issues
}

// hasCircularReference 检查是否存在循环引用
func (b *spanTreeBuilder) hasCircularReference(spans []model.Span, spanID string) bool {
	spanMap := make(map[string]*model.Span)
	for i := range spans {
		spanMap[spans[i].SpanID] = &spans[i]
	}

	visited := make(map[string]bool)
	currentSpan := spanMap[spanID]

	for currentSpan != nil {
		if visited[currentSpan.SpanID] {
			return true
		}
		visited[currentSpan.SpanID] = true

		if currentSpan.ParentSpanID == nil {
			break
		}
		currentSpan = spanMap[*currentSpan.ParentSpanID]
	}

	return false
}
