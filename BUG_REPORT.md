# Bug Report - CLI Tools Analysis

## Overview
This document lists all identified bugs and issues found in the CLI tools within the `clis` directory.

## 1. budget-tracker

### Bug 1: Missing Required Flag Validation
**File:** `cmd/add.go`
**Issue:** The `add` command doesn't validate that required flags (`amount`, `type`, `category`) are provided before creating an entry.
**Impact:** Users can create entries with zero amounts or empty strings, leading to invalid data.
**Location:** Lines 16-24

### Bug 2: Inconsistent Error Handling
**File:** `cmd/delete.go`
**Issue:** Error message "can't load shi" is unprofessional and doesn't provide useful information.
**Impact:** Poor user experience and debugging difficulty.
**Location:** Line 18

### Bug 3: Logic Error in LoadEntries
**File:** `data/store.go`
**Issue:** In `LoadEntries()` function, the error handling logic is inverted. When file doesn't exist, it should return empty slice, but the condition is wrong.
**Impact:** Function may return incorrect data when file doesn't exist.
**Location:** Lines 37-40

## 2. codebase-analyzer

### Bug 4: Resource Leak
**File:** `analyzer/scan.go`
**Issue:** `defer file.Close()` is called inside a loop in `filepath.WalkDir`, but if an error occurs, the file may not be closed properly.
**Impact:** Potential file descriptor leaks when processing many files.
**Location:** Lines 38-42

### Bug 5: Missing Error Handling
**File:** `analyzer/scan.go`
**Issue:** Multiple error conditions are silently ignored (file open errors, stat errors).
**Impact:** Silent failures may lead to incomplete analysis results.
**Location:** Lines 38-52

## 3. git-commit-analyzer

### Bug 6: Missing Input Validation
**File:** `gitutils/git.go`
**Issue:** No validation that the provided path is actually a git repository before executing git commands.
**Impact:** Will fail with confusing error messages if run on non-git directories.
**Location:** Lines 14-19

### Bug 7: Potential Index Out of Bounds
**File:** `gitutils/git.go`
**Issue:** String splitting assumes exactly 3 parts, but git log output might vary.
**Impact:** Could panic if git output format changes or is unexpected.
**Location:** Lines 24-28

## 4. go-reminder

### Bug 8: Typo in Usage Message
**File:** `main-pq-efficient.go`
**Issue:** Usage message has a typo: "Usage:%s<hh:mm> <text message\n>[priority=low|med|high]\n" - missing space after %s.
**Impact:** Confusing usage instructions for users.
**Location:** Line 50

### Bug 9: Missing Input Validation
**File:** `main-pq-efficient.go`
**Issue:** No validation that the priority value is one of the allowed values (low, med, high).
**Impact:** Invalid priority values are accepted silently.
**Location:** Lines 92-102

## 5. go-stock-scraper

### Bug 10: Hardcoded Stock Symbols
**File:** `main.go`
**Issue:** Stock symbols are hardcoded in the main function, making the tool inflexible.
**Impact:** Users cannot specify which stocks to fetch.
**Location:** Lines 45-51

### Bug 11: Missing API Key Validation
**File:** `main.go`
**Issue:** No validation that the API key is loaded successfully before making requests.
**Impact:** Will fail with confusing error messages if API key is missing or invalid.
**Location:** Lines 44-54

## 6. leet-helper

### Bug 12: Missing Error Handling for File Operations
**File:** `problem/problem.go`
**Issue:** No error handling for `os.MkdirAll` and `os.WriteFile` operations.
**Impact:** Silent failures when creating problem files.
**Location:** Lines 15-21

### Bug 13: Potential Path Traversal
**File:** `problem/problem.go`
**Issue:** User input is used directly in file path construction without sanitization.
**Impact:** Potential security vulnerability if malicious input is provided.
**Location:** Lines 11-13

## 7. Quiz-App

### Bug 14: Race Condition in Quiz Logic
**File:** `main.go`
**Issue:** The goroutine and channel logic in `runQuiz` has a potential race condition.
**Impact:** Quiz might not work correctly under certain timing conditions.
**Location:** Lines 61-77

### Bug 15: Missing Error Handling
**File:** `main.go`
**Issue:** `reader.ReadString('\n')` error is ignored.
**Impact:** Silent failures when reading user input.
**Location:** Line 62

## 8. website-status-checker

### Bug 16: Typo in Function Call
**File:** `main.go`
**Issue:** `Checker(c.String("domain:"), port)` has an extra colon in the flag name.
**Impact:** Will always pass empty string as domain, making the checker useless.
**Location:** Line 34

### Bug 17: Missing Connection Cleanup
**File:** `checker.go`
**Issue:** TCP connection is not closed after checking status.
**Impact:** Resource leak when checking multiple websites.
**Location:** Lines 12-20

## 9. mailchecker

### Bug 18: Missing Input Validation
**File:** `main.go`
**Issue:** No validation that the domain parameter is provided and is a valid domain format.
**Impact:** Will attempt to check invalid domains, leading to confusing error messages.
**Location:** Lines 51-55

### Bug 19: Inconsistent Error Handling
**File:** `main.go`
**Issue:** DNS lookup errors are logged but not returned to the user in a meaningful way.
**Impact:** Users won't know if domain checking failed due to network issues.
**Location:** Lines 72-95

## Summary

**Total Bugs Found:** 19
**Critical Issues:** 3 (Logic errors, security vulnerabilities)
**Medium Issues:** 8 (Missing validation, resource leaks)
**Minor Issues:** 8 (Typos, inconsistent error messages)

## Recommendations

1. Add comprehensive input validation to all CLI tools
2. Implement proper error handling and user-friendly error messages
3. Add resource cleanup for network connections and file handles
4. Sanitize user inputs to prevent security vulnerabilities
5. Add unit tests to catch logic errors and edge cases
6. Use consistent error handling patterns across all tools
