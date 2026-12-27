Define shift-selected as a function.
It accepts an integer sequence named samples, an integer named threshold, and another integer named offset.
Collect the samples values into a fresh sequence.
Retain each value only when it is greater than the threshold.
Replace each retained value with the sum of that value and the offset using checked addition before appending it.
