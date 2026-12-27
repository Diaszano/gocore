package semanticversion_test

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Diaszano/gocore/semanticversion"
)

func ExampleNew() {
	v, err := semanticversion.New("1.2.3-alpha.1+build.123")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(v.Major(), v.Minor(), v.Patch())
	fmt.Println(v.PreRelease(), v.BuildMetadata())

	_, err = semanticversion.New("v1.2.3")
	fmt.Println(errors.Is(err, semanticversion.ErrInvalid))
	// Output:
	// 1 2 3
	// alpha.1 build.123
	// true
}

func ExampleSemanticVersion_Compare() {
	var versions []semanticversion.SemanticVersion
	for _, text := range []string{"1.10.0", "1.2.0", "1.10.0-rc.1"} {
		v, err := semanticversion.New(text)
		if err != nil {
			fmt.Println(err)
			return
		}
		versions = append(versions, v)
	}

	slices.SortFunc(versions, semanticversion.SemanticVersion.Compare)
	fmt.Println(versions)
	// Output: [1.2.0 1.10.0-rc.1 1.10.0]
}
