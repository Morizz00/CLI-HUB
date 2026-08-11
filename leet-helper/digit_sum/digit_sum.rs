Sure, here's a solution in Rust programming language:

```rust
/*
 * This function takes a positive integer as input and returns the sum of its digits.
 * 
 * Parameters:
 * - num: The positive integer whose digit sum is to be calculated.
 * 
 * Returns:
 * The sum of the digits of the input number.
 */
fn digit_sum(num: u64) -> u64 {
    // Convert the input number to a string
    let num_str = num.to_string();
    
    // Initialize the sum to 0
    let mut sum = 0;
    
    // Iterate through each character in the string
    for c in num_str.chars() {
        // Convert the character to a digit and add it to the sum
        sum += c.to_digit(10).unwrap() as u64;
    }
    
    // Return the final sum
    sum
}

fn main() {
    // Test the digit_sum function with some examples
    println!("Digit sum of 123 is: {}", digit_sum(123)); // Output: 6
    println!("Digit sum of 456 is: {}", digit_sum(456)); // Output: 15
    println!("Digit sum of 789 is: {}", digit_sum(789)); // Output: 24
}
```

Here's a breakdown of the code:

1. The `digit_sum` function takes a positive integer `num` as input and returns the sum of its digits.
2. Inside the function, we first convert the input number to a string using the `to_string()` method.
3. We initialize a variable `sum` to 0, which will store the final sum of the digits.
4. We then iterate through each character in the string using a `for` loop and the `chars()` method.
5. For each character, we convert it to a digit using the `to_digit(10)` method, which returns an `Option<u32>`. We then unwrap the `Option` and cast the result to a `u64` to add it to the `sum` variable.
6. Finally, we return the `sum` variable, which contains the sum of the digits of the input number.
7. In the `main` function, we test the `digit_sum` function with some example inputs and print the results.

You can run this code in a Rust environment (e.g., using the Rust compiler or a Rust playground) to see the output.