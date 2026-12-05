
const token = localStorage.getItem("authToken");

function showValue(id, value) {
    const element = document.getElementById(id);

    if (!element) return;

    element.textContent =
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

    showValue(
        "displayExperience",
        profile.experience_years + " years"
    );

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

    if (status) {
        const allowedStatuses = ["pending", "approved", "rejected"];

        const currentStatus = allowedStatuses.includes(
            profile.verification_status
        )
            ? profile.verification_status
            : "pending";

        status.className = "status-badge " + currentStatus;

        status.textContent =
            "Verification " +
            currentStatus.charAt(0).toUpperCase() +
            currentStatus.slice(1);
    }
}

async function fetchDashboardProfile() {
    if (!token) {
        alert("Please login first.");
        window.location.href = "login.html";
        return;
    }

    try {
        const response = await fetch("/api/member/profile", {
            method: "GET",
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        const result = await response.json();

        if (response.status === 401) {
            localStorage.removeItem("authToken");
            localStorage.removeItem("currentUser");
            alert("Session expired. Please login again.");
            window.location.href = "login.html";
            return;
        }

        if (!response.ok) {
            alert(result.error || "Could not load member profile.");

            if (response.status === 404) {
                window.location.href = "member-profile.html";
            }

            return;
        }

        loadDashboard(result);

    } catch (error) {
        console.error(error);
        alert("Cannot connect to server.");
    }
}

fetchDashboardProfile();
