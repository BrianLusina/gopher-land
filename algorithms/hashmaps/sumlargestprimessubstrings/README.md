# Sum of Largest Prime Substrings

Given a string `s` consisting of digits, find all unique prime numbers that can be formed by converting any contiguous
substring of `s` into an integer.

Return the sum of the 3 largest unique prime numbers obtained. If fewer than 3 unique prime numbers exist, return the
sum of all available unique prime numbers. If no prime numbers can be formed, return 0

---

## Examples

**Example 1:**

```text
Input: s = "12234"

Output: 1469

Explanation:

The unique prime numbers formed from the substrings of "12234" are 2, 3, 23, 223, and 1223.
The 3 largest primes are 1223, 223, and 23. Their sum is 1469.
```

**Example 2:**

```text
Input: s = "111"

Output: 11

Explanation:

The unique prime number formed from the substrings of "111" is 11.
Since there is only one prime number, the sum is 11.
```

---

## **Constraints**

- `1 <= s.length <= 10`
- `s` consists of only digits.

---

## Hints

- Iterate over all substrings of `s` to generate candidate numbers.
- Check each candidate for primality in `O(sqrt(n))` time.
- Store unique primes, then sum the three largest (or all if fewer than three).
