package utils

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	recommendation "gitlab.alibaba-inc.com/cos/unified-resource-api/apis/autoscaling/v1alpha1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"testing"
)

func TestRecommendationListerMock_List(t *testing.T) {
	// 初始化 mock
	mockLister := new(RecommendationListerMock)

	// 准备测试数据
	expectedRecs := []*recommendation.Recommendation{
		{
			ObjectMeta: meta.ObjectMeta{Name: "test"},
		},
	}
	testSelector := labels.Everything()

	// 设置预期调用和返回值
	mockLister.On("List", testSelector).Return(expectedRecs, nil)

	// 执行被测试方法
	result, err := mockLister.List(testSelector)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, expectedRecs, result)
	mockLister.AssertExpectations(t)
}

// 定义 NamespaceListerMock 实现 RecommendationNamespaceLister 接口
type NamespaceListerMock struct {
	mock.Mock
}

func (m *NamespaceListerMock) List(selector labels.Selector) ([]*recommendation.Recommendation, error) {
	args := m.Called(selector)
	return args.Get(0).([]*recommendation.Recommendation), args.Error(1)
}

func (m *NamespaceListerMock) Get(name string) (*recommendation.Recommendation, error) {
	args := m.Called(name)
	return args.Get(0).(*recommendation.Recommendation), args.Error(1)
}

func TestRecommendationListerMock_Recommendations(t *testing.T) {
	// 初始化 mocks
	mockLister := new(RecommendationListerMock)
	mockNsLister := new(NamespaceListerMock)

	// 准备测试数据
	testNamespace := "test"

	// 设置预期调用和返回值 - 返回模拟的命名空间Lister
	mockLister.On("Recommendations", testNamespace).Return(mockNsLister)

	// 执行被测试方法
	result := mockLister.Recommendations(testNamespace)

	// 验证结果
	assert.Equal(t, mockNsLister, result)
	mockLister.AssertExpectations(t)
}
