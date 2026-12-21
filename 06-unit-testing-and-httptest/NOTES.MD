unit testing

tax.go is the main code. and tax_test.go is the test code.

for testing file to work it has to be in the same folder as the main code file. and has to have the same package name as the main code file.
inside test file need a import "testing" package to write test cases. and few rules that are professional do wether its necessary or doing it for good habit. in example 

the main func for testing used the same name in the main code. except in testing add word Test infront of it like this.
Naming your test function (func TestCalculateNetSalary(t *testing.T)): Adding Test in front tells Go's go test command "this function is a unit test—run it automatically!". and then the argument inside parentheses (t *testing.T) is t which is for local var. and *Testing.T is a pointer for imported package which is Testing package in the go library. and T is the Struct insdie its Testing package. developers often give it a single capital letter matching the package name (testing.T for Tests, testing.B for Benchmarks).

then for the testing u crated a dummy struct normally put a name then input and the expected result u wanted. 

after testing func declaration and dummy struct are made. use range to read dummy data and execute test. 
for _, tc := range test { } 
in range  _, tc := range tests Splits the Two Values
• Row 0: {name: "Low salary tax-free", input: 30, expected: 30}
On each step of the loop, range gives you both pieces:
1. First variable (_): The row position number (0, then 1, then 2). Since we don't need to print "Row 0" or "Row 1", _ throws that number away so Go doesn't give an "unused variable" error.
2. Second variable (tc): The actual struct row ({name, input, expected}) at that position.

why not just write tc := cause in go Range on a slice always gives 2 value 1st one is Row Index (0,1,2) and 2nd is the row value which called Go Struct Literal. so when u dont need the row index just use _, tc to ignore it 

next is t.Run(tc.name, func(t *testing.T) { - })

Why t.Run Needs func(t *testing.T) { ... }

Think of t.Run(name, testFunction) like scheduling a mini-test:
1. First Argument (tc.name): Gives that mini-test a readable label in your terminal (e.g., "Low salary tax-free").
2. Second Argument (func(t *testing.T) { ... }): In Go, functions are values—so instead of defining 3 separate named functions at the bottom of your file, you wrap the test check inside an inline anonymous function (func(t *testing.T)) and hand it directly to t.Run to execute.

then next is got := CalculateNetSalary(tc.input)
this line is declaring local var for using the main code logic and this line is very important. cause it pulled the main code func which the point of this testing file. and use a dummy input only for the test. 

if got != tc.expected 
then this line is comparing the got var that have the result of the test using main code and compare it to the expected result in test file. which is tc.expected.
