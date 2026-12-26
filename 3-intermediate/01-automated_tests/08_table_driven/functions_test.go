package some_package

import("testing")

// table-driven test: each test case is a line in a table (slice of structs) and a single loop runs all of them.
// It's the most common way to write tests in Go. Use it in real world tests.

// go test																			 (run all tests)
// go test -v                                    (print each subtest by name)
// go test -run TestStudentPass                  (run only this function)
// go test -run 'TestStudentPass/empty_list'     (run only one case. Spaces in the name become underline)

func TestStudentPass(t *testing.T){
	tests := []struct{
		name string
		grades []int
		average int
		expectedResult bool
	}{
		{"average above the minimum", []int{3,7,6}, 5, true},
		{"average below the minimum", []int{3,7,6}, 6, false},
		{"average equals to the minimum", []int{2,6}, 4, true},
		{"single grade above the minimum", []int{5}, 5, true},
		{"single grade below the minimum", []int{5}, 6, false},
		{"empty list", []int{}, 0, false},
		{"nil list", nil, 0, false},
	}

	for _, test := range(tests) {
		// t.Run creates a subtest. If one case fails, the others still run
		t.Run(test.name, func(t *testing.T){
			got := StudentPass(test.grades, test.average)
			if( got != test.expectedResult ){
				// t.Errorf logs the failure and continues.
				t.Errorf("StudentPass(%v, %d) = %v, expectedResult %v", test.grades, test.average, got, test.expectedResult)
				// t.Fatalf logs and stops this subtest
				t.Fatalf("StudentPass(%v, %d) = %v, expectedResult %v", test.grades, test.average, got, test.expectedResult)
			}
		})
	}
}

// when the function returns an error, add a "expectedErr" column in the table
func TestDivide(t *testing.T){
	tests := []struct{
		name string
		a int
		b int
		expected int
		expectedErr bool
	}{
		// naming the fields is better when there are many columns. Omitted fields have the zero value
		{name: "exact division", a: 10, b: 2, expected: 5},
		{name: "truncated division", a: 7, b: 2, expected: 3},
		{name: "negative number", a: -10, b: 2, expected: -5},
		{name: "division by zero", a: 10, b: 0, expectedErr: true},
	}

	for _, tt := range(tests) {
		t.Run(tt.name, func(t *testing.T){
			// t.Parallel runs the subtest in parallel. Only use it when they don't share data that can change.
			// OBS: before Go 1.22 it was necessary to write "tt := tt" before t.Run, because all the
			// iterations shared the same variable. You will see it in old code
			t.Parallel()

			got, err := Divide(tt.a, tt.b)
			checkError(t, err, tt.expectedErr)
			if( got != tt.expected ){
				t.Errorf("Divide(%d, %d) = %d, expected %d", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}

func checkError(t *testing.T, err error, expectedErr bool){
	t.Helper() // t.Helper makes the failure point to the line that called checkError, not to a line inside it
	if( (err != nil) != expectedErr ){
		t.Fatalf("error = %v, expectedErr = %v", err, expectedErr)
	}
}
