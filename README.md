# Stability Team Technical Test

## Issues Identified

1. The `GetTask` function in `task_handler` returns a `200 OK` status when the task is not found. This should return `404 Not Found` instead.
2. There is no validation in the `GetTask` and `DeleteTask` handlers, particularly for invalid IDs or parsing errors.
3. The `GetTaskByID` function returns a pointer to a copied value rather than the original task in the slice. As a result, any changes made to the returned task will not affect the original slice element.

## Fixes Implemented

1. Updated the `GetTask` function in `task_handler` to return `404 Not Found` instead of `200 OK` when the task does not exist.
2. Added ID validation and returned `400 Bad Request` when the provided ID is invalid.
3. Updated `GetTaskByID` to return a pointer to the actual task in the slice rather than a copy.

## Improvement Added

In the `DeleteTask` function, the loop previously continued iterating even after the target task had been deleted. I optimized this by returning immediately after deletion to stop the loop. I also added a `false` return value when the ID is not found, allowing the caller to determine whether the deletion was successful.
