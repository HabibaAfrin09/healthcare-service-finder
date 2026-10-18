
const demoProfile = {
    full_name: "Demo Healthcare Member",
    member_type: "doctor",
    degree: "MBBS",
    qualifications: "FCPS",
    specialty: "Cardiology",
    experience_years: 5,
    workplace_name: "Demo Medical Center",
    workplace_type: "private",
    consultation_fee: 500,
    assistant_phone: "01712345678",
    available_times: "Sunday - Thursday, 5 PM - 9 PM",
    verification_status: "pending"
};

function showValue(id, value) {
    document.getElementById(id).textContent =
        value === null || value === undefined || value === ""
            ? "—"
            : value;
}

function loadDashboard(profile) {
    showValue("displayName", profile.full_name);
    showValue("displayType", profile.member_type);
    showValue("displayDegree", profile.degree);
    showValue("displayQualifications", profile.qualifications);
    showValue("displaySpecialty", profile.specialty);
    showValue("displayExperience", profile.experience_years + " years");
    showValue("displayWorkplace", profile.workplace_name);
    showValue("displayWorkplaceType", profile.workplace_type);

    showValue(
        "displayFee",
        profile.consultation_fee == null
            ? null
            : "৳" + profile.consultation_fee
    );

    showValue("displayPhone", profile.assistant_phone);
    showValue("displayTimes", profile.available_times);

    const status = document.getElementById("verificationStatus");
    const allowedStatuses = ["pending", "approved", "rejected"];
    const currentStatus = allowedStatuses.includes(profile.verification_status)
        ? profile.verification_status
        : "pending";

    status.className = "status-badge " + currentStatus;
    status.textContent =
        "Verification " +
        currentStatus.charAt(0).toUpperCase() +
        currentStatus.slice(1);
}

loadDashboard(demoProfile);
