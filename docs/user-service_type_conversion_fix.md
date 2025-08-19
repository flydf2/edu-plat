# User Service Type Conversion Fix

## Issue Summary
The user-service was encountering build errors when trying to directly convert request DTO struct arrays to model struct arrays in the teacher_service.go file. These errors occurred in the CertifyTeacher and UpdateTeacherProfile methods.

## Error Details
```
# github.com/edt-platform/service-edt-plat/services/user-service/internal/service 
../../internal/service/teacher_service.go:80:46: cannot convert req.EducationDetails (variable of type []request.EducationDetail) to type model.EducationDetails 
../../internal/service/teacher_service.go:81:42: cannot convert req.Certificates (variable of type []request.Certificate) to type model.Certificates 
../../internal/service/teacher_service.go:82:36: cannot convert req.Awards (variable of type []request.Award) to type model.Awards 
../../internal/service/teacher_service.go:83:45: cannot convert req.TeachingHistory (variable of type []request.TeachingExperience) to type model.TeachingHistory 
../../internal/service/teacher_service.go:163:53: cannot convert req.EducationDetails (variable of type []request.EducationDetail) to type model.EducationDetails 
../../internal/service/teacher_service.go:166:45: cannot convert req.Certificates (variable of type []request.Certificate) to type model.Certificates 
../../internal/service/teacher_service.go:169:33: cannot convert req.Awards (variable of type []request.Award) to type model.Awards 
../../internal/service/teacher_service.go:172:51: cannot convert req.TeachingHistory (variable of type []request.TeachingExperience) to type model.TeachingHistory
```

## Root Cause
Go does not allow direct conversion between slices of different struct types, even if the structs have identical fields. The code was attempting to directly convert slices from the request package to slices in the model package.

## Solution
Implemented conversion functions to manually map each field from the request DTOs to the corresponding model types:

1. Added the following conversion functions:
   - `convertEducationDetails`
   - `convertCertificates`
   - `convertAwards`
   - `convertTeachingHistory`

2. Updated the `CertifyTeacher` and `UpdateTeacherProfile` methods to use these conversion functions instead of direct type casting.

## Files Modified
- `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/service/teacher_service.go`

## Verification
A test build script was created and executed, confirming the build is now successful.

## Implementation Details
The conversion functions iterate over each element in the request slices, create a new model struct for each element, and populate the fields with values from the request struct.

Example conversion function:
```go
// convertEducationDetails 转换教育背景详情
func convertEducationDetails(reqDetails []request.EducationDetail) model.EducationDetails {
	var details model.EducationDetails
	for _, reqDetail := range reqDetails {
		detail := model.EducationDetail{
			Degree:         reqDetail.Degree,
			School:         reqDetail.School,
			Major:          reqDetail.Major,
			GraduationYear: reqDetail.GraduationYear,
			GPA:            reqDetail.GPA,
			Honors:         reqDetail.Honors,
		}
		details = append(details, detail)
	}
	return details
}
```