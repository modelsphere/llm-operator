package helm

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/modelsphere/llm-operator/internal/testutil/cases"
)

// conflictCase is one FieldManagerConflict input. kind selects how the error
// is built; message is the text kinds that carry one.
type conflictCase struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Inputs      struct {
		Kind    string `json:"kind"`
		Message string `json:"message,omitempty"`
	} `json:"inputs"`
	Expected struct {
		Conflict bool `json:"conflict"`
	} `json:"expected"`
}

func TestFieldManagerConflict(t *testing.T) {
	cases.Run(t, "testdata/conflict", runConflictCase)
}

func runConflictCase(t *testing.T, tc conflictCase) {
	t.Helper()
	err, buildErr := conflictErr(tc.Inputs.Kind, tc.Inputs.Message)
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	if got := FieldManagerConflict(err); got != tc.Expected.Conflict {
		t.Fatalf("FieldManagerConflict() = %v, want %v\nerr: %v", got, tc.Expected.Conflict, err)
	}
}

func conflictErr(kind, message string) (error, error) {
	switch kind {
	case "nil":
		return nil, nil
	case "cause":
		return applyCause(message), nil
	case "causeWrapped":
		return helmWrap(deployGVK, "qwen", applyCause(message)), nil
	case "causeDoubleWrapped":
		return fmt.Errorf("failed pre-install: %w", helmWrap(deployGVK, "qwen", applyCause(message))), nil
	case "message":
		if message == "" {
			return nil, errors.New("kind message needs a message")
		}
		return errors.New(message), nil
	case "resourceVersion":
		return resourceVersionConflict(), nil
	case "resourceVersionWrapped":
		return helmWrap(deployGVK, "qwen", resourceVersionConflict()), nil
	case "serverConflict":
		status := apierrors.NewGenericServerResponse(http.StatusConflict, http.MethodPatch, schema.GroupResource{Resource: "deployments"}, "qwen", "proxy", 0, true)
		return helmWrap(deployGVK, "qwen", status), nil
	case "resourceQuota":
		return resourceQuotaConflict(), nil
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

var deployGVK = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}

// applyCause is a field-manager StatusError. Another cause is listed first
// so a check of only the first cause misses it. message is the status text;
// it is not the official apply line unless the case says so.
func applyCause(message string) error {
	if message == "" {
		message = "FieldManagerConflict on .spec.replicas"
	}
	return apierrors.NewApplyConflict([]metav1.StatusCause{
		{Type: metav1.CauseTypeUnexpectedServerResponse, Message: "proxy"},
		{
			Type:    metav1.CauseTypeFieldManagerConflict,
			Message: `conflict with "kubectl"`,
			Field:   ".spec.replicas",
		},
	}, message)
}

func resourceVersionConflict() error {
	return apierrors.NewConflict(
		schema.GroupResource{Group: "apps", Resource: "deployments"},
		"qwen",
		errors.New("the object has been modified; please apply your changes to the latest version and try again"),
	)
}

func resourceQuotaConflict() error {
	status := apierrors.NewConflict(
		schema.GroupResource{Resource: "resourcequotas"},
		"compute-resources",
		errors.New("the object has been modified; please apply your changes to the latest version and try again"),
	)
	gvk := schema.GroupVersionKind{Version: "v1", Kind: "ResourceQuota"}
	return helmWrap(gvk, "compute-resources", status)
}

// helmWrap is the server-side apply wrapper in helm.sh/helm/v4 pkg/kube.
func helmWrap(gvk schema.GroupVersionKind, name string, err error) error {
	return fmt.Errorf("conflict occurred while applying object %s/%s %s: %w", "default", name, gvk.String(), err)
}
