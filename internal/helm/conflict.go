package helm

import (
	"errors"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FieldManagerConflict reports a server-side apply field-manager conflict.
// A resourceVersion conflict, a quota conflict, and any other 409 are not one.
func FieldManagerConflict(err error) bool {
	for e := err; e != nil; e = errors.Unwrap(e) {
		if fieldManagerStatus(e) || applyConflictText(e.Error()) {
			return true
		}
	}
	return false
}

func fieldManagerStatus(err error) bool {
	status, ok := err.(apierrors.APIStatus)
	if !ok {
		return false
	}
	details := status.Status().Details
	if details == nil {
		return false
	}
	for _, cause := range details.Causes {
		if cause.Type == metav1.CauseTypeFieldManagerConflict {
			return true
		}
	}
	return false
}

// applyConflictText matches the apiserver apply conflict message,
// "Apply failed with <n> conflict(s):", together with "conflict with" or
// "conflicts with". Either phrase alone is not enough.
func applyConflictText(msg string) bool {
	if !strings.Contains(msg, "conflict with") && !strings.Contains(msg, "conflicts with") {
		return false
	}
	const lead = "Apply failed with "
	for rest := msg; ; {
		i := strings.Index(rest, lead)
		if i < 0 {
			return false
		}
		after := rest[i+len(lead):]
		n := 0
		for n < len(after) && after[n] >= '0' && after[n] <= '9' {
			n++
		}
		if n > 0 {
			tail := after[n:]
			if strings.HasPrefix(tail, " conflicts:") || strings.HasPrefix(tail, " conflict:") {
				return true
			}
		}
		rest = after
	}
}
