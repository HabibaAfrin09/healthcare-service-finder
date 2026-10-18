
package main

import "testing"

func TestMemberProfileValidation(t *testing.T) {
	tests := []struct {
		name    string
		profile MemberProfileRequest
		wantErr bool
	}{
		{
			name: "Valid doctor profile",
			profile: MemberProfileRequest{
				MemberType:      "doctor",
				ExperienceYears: 5,
				AssistantPhone:  "01712345678",
			},
			wantErr: false,
		},
		{
			name: "Valid nurse profile",
			profile: MemberProfileRequest{
				MemberType:      "nurse",
				ExperienceYears: 2,
			},
			wantErr: false,
		},
		{
			name: "Valid midwife profile",
			profile: MemberProfileRequest{
				MemberType:      "midwife",
				ExperienceYears: 3,
			},
			wantErr: false,
		},
		{
			name: "Invalid member type",
			profile: MemberProfileRequest{
				MemberType: "student",
			},
			wantErr: true,
		},
		{
			name: "Negative experience",
			profile: MemberProfileRequest{
				MemberType:      "doctor",
				ExperienceYears: -2,
			},
			wantErr: true,
		},
		{
			name: "Experience above maximum",
			profile: MemberProfileRequest{
				MemberType:      "doctor",
				ExperienceYears: 90,
			},
			wantErr: true,
		},
		{
			name: "Invalid assistant phone",
			profile: MemberProfileRequest{
				MemberType:     "doctor",
				AssistantPhone: "12345",
			},
			wantErr: true,
		},
		{
			name: "Negative consultation fee",
			profile: MemberProfileRequest{
				MemberType:      "doctor",
				ConsultationFee: floatPointer(-500),
			},
			wantErr: true,
		},
		{
			name: "Valid consultation fee",
			profile: MemberProfileRequest{
				MemberType:      "doctor",
				ConsultationFee: floatPointer(500),
			},
			wantErr: false,
		},
		{
			name: "Invalid workplace type",
			profile: MemberProfileRequest{
				MemberType:     "doctor",
				WorkplaceType:  "international",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMemberProfile(&tt.profile)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"validateMemberProfile() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func floatPointer(value float64) *float64 {
	return &value
}
