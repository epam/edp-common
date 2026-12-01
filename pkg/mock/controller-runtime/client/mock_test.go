package client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestMockClient(t *testing.T) {
	t.Parallel()

	mockClient := &Client{}

	assert.Implements(t, (*client.Client)(nil), mockClient)
}

func TestMockClient_GroupVersionKindFor(t *testing.T) {
	t.Parallel()

	obj := &corev1.ConfigMap{}
	gvk := schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"}

	mockClient := &Client{}
	mockClient.On("GroupVersionKindFor", obj).Return(gvk, nil)

	got, err := mockClient.GroupVersionKindFor(obj)

	assert.NoError(t, err)
	assert.Equal(t, gvk, got)
	mockClient.AssertExpectations(t)
}

func TestMockClient_IsObjectNamespaced(t *testing.T) {
	t.Parallel()

	obj := &corev1.ConfigMap{}
	errNoMapping := errors.New("no mapping")

	mockClient := &Client{}
	mockClient.On("IsObjectNamespaced", obj).Return(false, errNoMapping)

	got, err := mockClient.IsObjectNamespaced(obj)

	assert.ErrorIs(t, err, errNoMapping)
	assert.False(t, got)
	mockClient.AssertExpectations(t)
}
