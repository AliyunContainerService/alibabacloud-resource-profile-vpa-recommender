package utils

import (
	"github.com/stretchr/testify/mock"
	recommendation "gitlab.alibaba-inc.com/cos/unified-resource-api/apis/autoscaling/v1alpha1"
	rpLister "gitlab.alibaba-inc.com/cos/unified-resource-api/client/listers/autoscaling/v1alpha1"
	"k8s.io/apimachinery/pkg/labels"
)

// RecommendationListerMock 实现 RecommendationLister 接口
type RecommendationListerMock struct {
	mock.Mock
}

func (m *RecommendationListerMock) List(selector labels.Selector) ([]*recommendation.Recommendation, error) {
	args := m.Called(selector)
	return args.Get(0).([]*recommendation.Recommendation), args.Error(1)
}

func (m *RecommendationListerMock) Recommendations(namespace string) rpLister.RecommendationNamespaceLister {
	args := m.Called(namespace)
	return args.Get(0).(rpLister.RecommendationNamespaceLister)
}
