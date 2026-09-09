Define filter-and-copy as a function.
It accepts an integer sequence named input and an integer named threshold.
Call filter-values with the input as input and the threshold as threshold, storing the result as filtered.
Call copy-values with the filtered as input, storing the result as copied.
Return the copied.
Define copy-values as a function.
It accepts an integer sequence named input.
Collect the input values in encounter order into a fresh sequence.
Retain every occurrence.
Define filter-values as a function.
It accepts an integer sequence named input and an integer named threshold.
Collect the input values in encounter order into a fresh sequence.
Retain each value only when it is greater than the threshold.
Replace each retained value with the doubled value of that value before appending it.
