-- 007_question_sets.sql: Question Sets for Student Reviews + Coordinator Assignment

CREATE TABLE IF NOT EXISTS question_sets (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    questions  JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE exam_coordinators
    ADD COLUMN IF NOT EXISTS question_set_id UUID REFERENCES question_sets(id) ON DELETE SET NULL;

INSERT INTO question_sets (name, questions) VALUES
(
    'Set 1',
    '[
        "Write a C program to find the largest element in an array and print its index.",
        "Find the sum of alternate elements.",
        "Find the minimum element and swap it with the last element.",
        "Write a C program to print all prime numbers in an array."
    ]'::jsonb
),
(
    'Set 2',
    '[
        "Write a C program to merge two arrays and print the merged array.",
        "Count the number of elements that are greater than both the first and last elements.",
        "Find the sum of all elements that appear after the largest element.",
        "Write a C program to count positive numbers in an array."
    ]'::jsonb
),
(
    'Set 3',
    '[
        "Write a C program to separate even and odd numbers into two different arrays and find the sum of both the arrays.",
        "Find the largest element and swap it with the first element.",
        "Find the sum of the first and last even numbers in an array.",
        "Write a C program to check whether the array is sorted in ascending order. If not, print the first index where the order is violated."
    ]'::jsonb
),
(
    'Set 4',
    '[
        "Swap the largest and smallest elements and print the updated array.",
        "Find the count of elements greater than the first element.",
        "Write a C program to find and print the count of unique elements in an array.",
        "Write a C program to replace all negative numbers in an array with zero and count how many replacements were made."
    ]'::jsonb
),
(
    'Set 5',
    '[
        "Find the numbers whose square is greater than 100.",
        "Find the sum of all elements that appear before the smallest element.",
        "Write a C program to find the smallest and largest elements in an array. Then, print the number of elements that lie between the smallest and largest elements (excluding the smallest and largest themselves).",
        "Write a C program to find the sum of elements at even indices and odd indices separately."
    ]'::jsonb
),
(
    'Set 6',
    '[
        "Find the largest element and swap it with the first element.",
        "Write a C program to count positive numbers in an array.",
        "Find the sum of alternate elements.",
        "Write a C program to merge two arrays and print the merged array."
    ]'::jsonb
),
(
    'Set 7',
    '[
        "Write a C program to print all prime numbers in an array.",
        "Find the minimum element and swap it with the last element.",
        "Write a C program to replace all negative numbers in an array with zero and count how many replacements were made.",
        "Find the sum of the first and last even numbers in an array."
    ]'::jsonb
),
(
    'Set 8',
    '[
        "Write a C program to check whether the array is sorted in ascending order. If not, print the first index where the order is violated.",
        "Swap the largest and smallest elements and print the updated array.",
        "Find the numbers whose square is greater than 100.",
        "Write a C program to find the largest element in an array and print its index."
    ]'::jsonb
),
(
    'Set 9',
    '[
        "Write a C program to separate even and odd numbers into two different arrays and find the sum of both the arrays.",
        "Find the sum of all elements that appear after the largest element.",
        "Find the count of elements greater than the first element.",
        "Write a C program to find and print the count of unique elements in an array."
    ]'::jsonb
),
(
    'Set 10',
    '[
        "Write a C program to find the smallest and largest elements in an array. Then, print the number of elements that lie between the smallest and largest elements (excluding the smallest and largest themselves).",
        "Find the sum of all elements that appear before the smallest element.",
        "Write a C program to find the sum of elements at even indices and odd indices separately.",
        "Count the number of elements that are greater than both the first and last elements."
    ]'::jsonb
),
(
    'Set 11',
    '[
        "Write a C program to merge two arrays and print the merged array.",
        "Find the minimum element and swap it with the last element.",
        "Write a C program to print all prime numbers in an array.",
        "Find the numbers whose square is greater than 100."
    ]'::jsonb
),
(
    'Set 12',
    '[
        "Write a C program to replace all negative numbers in an array with zero and count how many replacements were made.",
        "Find the sum of alternate elements.",
        "Find the largest element and swap it with the first element.",
        "Write a C program to count positive numbers in an array."
    ]'::jsonb
),
(
    'Set 13',
    '[
        "Swap the largest and smallest elements and print the updated array.",
        "Write a C program to find the largest element in an array and print its index.",
        "Find the sum of the first and last even numbers in an array.",
        "Write a C program to check whether the array is sorted in ascending order. If not, print the first index where the order is violated."
    ]'::jsonb
),
(
    'Set 14',
    '[
        "Write a C program to find and print the count of unique elements in an array.",
        "Find the count of elements greater than the first element.",
        "Write a C program to separate even and odd numbers into two different arrays and find the sum of both the arrays.",
        "Find the sum of all elements that appear before the smallest element."
    ]'::jsonb
)
ON CONFLICT (name) DO NOTHING;
