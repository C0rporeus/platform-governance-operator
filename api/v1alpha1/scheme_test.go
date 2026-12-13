package v1alpha1

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
)

// rootKinds returns every type of the package that implements runtime.Object through a
// generated DeepCopyObject, which controller-gen emits for each +kubebuilder:object:root type.
func rootKinds(t *testing.T) []string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "zz_generated.deepcopy.go", nil, 0)
	if err != nil {
		t.Fatalf("parsing the generated deepcopy file: %v", err)
	}

	var kinds []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "DeepCopyObject" {
			continue
		}
		star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if ident, ok := star.X.(*ast.Ident); ok {
			kinds = append(kinds, ident.Name)
		}
	}
	return kinds
}

// TestAddToSchemeRegistersEveryKind fails when a new root type is added to the API but not to
// addKnownTypes: nothing else registers it, and the compiler would not notice.
func TestAddToSchemeRegistersEveryKind(t *testing.T) {
	t.Parallel()

	kinds := rootKinds(t)
	if len(kinds) == 0 {
		t.Fatal("found no root kinds in zz_generated.deepcopy.go; the test is not checking anything")
	}

	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}

	for _, kind := range kinds {
		if !scheme.Recognizes(GroupVersion.WithKind(kind)) {
			t.Errorf("kind %s is not registered in addKnownTypes (api/v1alpha1/groupversion_info.go)", kind)
		}
	}
}
