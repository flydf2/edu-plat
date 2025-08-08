# User Service BirthDate Field Fix

## Issue
Error 1292 (22007): Incorrect date value: '0000-00-00' for column 'birth_date' at row 1

## Problem Analysis
The `birth_date` column in the `users` table was defined as a non-nullable `time.Time` type in the User model. When a record was created without specifying a birth date, GORM would attempt to insert the zero value '0000-00-00', which is invalid for MySQL.

## Solution
Modified the `BirthDate` field in `user.go` to:
1. Use a pointer type `*time.Time` to allow NULL values
2. Add `gorm:"default:null"` tag to set NULL as the default value
3. Add `json:"birth_date,omitempty"` tag to exclude the field from JSON output when it's null

## Code Changes
```go
// Before
BirthDate    time.Time `json:"birth_date"`

// After
BirthDate    *time.Time `gorm:"default:null" json:"birth_date,omitempty"`
```

## Impact
- The database will now store NULL instead of '0000-00-00' for records without a birth date
- JSON responses will omit the `birth_date` field when it's not set
- This fixes the MySQL error 1292 related to invalid date values