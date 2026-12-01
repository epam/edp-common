package client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var errMocked = errors.New("mocked")

func newConfigMap(name string) *corev1.ConfigMap {
	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Data:       map[string]string{"key": "value"},
	}
}

func TestMockClient(t *testing.T) {
	t.Parallel()

	mockClient := &Client{}

	assert.Implements(t, (*client.Client)(nil), mockClient)
}

func TestMockClient_NotImplemented(t *testing.T) {
	t.Parallel()

	mockClient := &Client{}

	assert.Panics(t, func() { mockClient.Scheme() })
	assert.Panics(t, func() { mockClient.RESTMapper() })
	assert.Panics(t, func() { mockClient.SubResource("status") })
}

func TestMockClient_ReturnsMockedError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	obj := newConfigMap("cm")
	key := client.ObjectKeyFromObject(obj)
	list := &corev1.ConfigMapList{}

	mockClient := &Client{}
	mockClient.On("Get", key, obj).Return(errMocked)
	mockClient.On("List", list, mock.Anything).Return(errMocked)
	mockClient.On("Create", obj, mock.Anything).Return(errMocked)
	mockClient.On("Update", obj, mock.Anything).Return(errMocked)
	mockClient.On("Patch", obj, mock.Anything).Return(errMocked)
	mockClient.On("Delete", obj, mock.Anything).Return(errMocked)

	assert.ErrorIs(t, mockClient.Get(ctx, key, obj), errMocked)
	assert.ErrorIs(t, mockClient.List(ctx, list), errMocked)
	assert.ErrorIs(t, mockClient.Create(ctx, obj), errMocked)
	assert.ErrorIs(t, mockClient.Update(ctx, obj), errMocked)
	assert.ErrorIs(t, mockClient.Patch(ctx, obj, client.Merge), errMocked)
	assert.ErrorIs(t, mockClient.Delete(ctx, obj), errMocked)
	mockClient.AssertExpectations(t)
}

func TestMockClient_DelegatesToParent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	parent := fake.NewClientBuilder().Build()
	obj := newConfigMap("cm")
	key := client.ObjectKeyFromObject(obj)
	list := &corev1.ConfigMapList{}
	got := &corev1.ConfigMap{}

	mockClient := &Client{}
	mockClient.On("Create", obj, mock.Anything).Return(parent)
	mockClient.On("Get", key, got).Return(parent)
	mockClient.On("List", list, mock.Anything).Return(parent)
	mockClient.On("Update", obj, mock.Anything).Return(parent)
	mockClient.On("Patch", obj, mock.Anything).Return(parent)
	mockClient.On("Delete", obj, mock.Anything).Return(parent)

	require.NoError(t, mockClient.Create(ctx, obj))

	require.NoError(t, mockClient.Get(ctx, key, got))
	assert.Equal(t, "value", got.Data["key"])

	require.NoError(t, mockClient.List(ctx, list, client.InNamespace("default")))
	assert.Len(t, list.Items, 1)

	obj.Data["key"] = "updated"
	require.NoError(t, mockClient.Update(ctx, obj))

	obj.Data["key"] = "patched"
	require.NoError(t, mockClient.Patch(ctx, obj, client.Merge))

	stored := &corev1.ConfigMap{}
	require.NoError(t, parent.Get(ctx, key, stored))
	assert.Equal(t, "patched", stored.Data["key"])

	require.NoError(t, mockClient.Delete(ctx, obj))
	assert.Error(t, parent.Get(ctx, key, &corev1.ConfigMap{}))

	mockClient.AssertExpectations(t)
}

func TestMockClient_Status(t *testing.T) {
	t.Parallel()

	writer := fake.NewClientBuilder().Build().Status()

	mockClient := &Client{}
	mockClient.On("Status").Return(writer)

	assert.Equal(t, writer, mockClient.Status())
	mockClient.AssertExpectations(t)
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

	mockClient := &Client{}
	mockClient.On("IsObjectNamespaced", obj).Return(false, errMocked)

	got, err := mockClient.IsObjectNamespaced(obj)

	assert.ErrorIs(t, err, errMocked)
	assert.False(t, got)
	mockClient.AssertExpectations(t)
}
