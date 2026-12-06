
const memberForm = document.getElementById("memberProfileForm");
const memberMessage = document.getElementById("memberMessage");

const token = localStorage.getItem("authToken");
let profileExists = false;

if (!token) {
    alert("Please login first.");
    window.location.href = "login.html";
}

function showMessage(message, color = "red") {
    memberMessage.textContent = message;
    memberMessage.style.color = color;
}

function getProfileData() {
    const experienceValue = document.getElementById("experience").value;
    const feeValue = document.getElementById("consultationFee").value;

    return {
        member_type: document.getElementById("memberType").value,
        degree: document.getElementById("degree").value.trim(),
        qualifications: document.getElementById("qualifications").value.trim(),
        specialty: document.getElementById("specialty").value.trim(),
        experience_years: Number(experienceValue),
        workplace_name: document.getElementById("workplaceName").value.trim(),
        workplace_type: document.getElementById("workplaceType").value,
        consultation_fee: feeValue === "" ? null : Number(feeValue),
        assistant_phone: document.getElementById("assistantPhone").value.trim(),
        available_times: document.getElementById("availableTimes").value.trim()
    };
}

function validateProfile(data) {
    if (!["doctor", "nurse", "midwife"].includes(data.member_type)) {
        return "Please select a valid member type.";
    }

    if (
        document.getElementById("experience").value === "" ||
        !Number.isInteger(data.experience_years) ||
        data.experience_years < 0 ||
        data.experience_years > 80
    ) {
        return "Enter valid experience (0-80 years).";
    }

    if (
        data.assistant_phone &&
        !/^01[0-9]{9}$/.test(data.assistant_phone)
    ) {
        return "Enter a valid 11-digit assistant phone number.";
    }

    if (
        data.consultation_fee !== null &&
        (!Number.isFinite(data.consultation_fee) ||
            data.consultation_fee < 0 ||
            data.consultation_fee > 99999999.99)
    ) {
        return "Enter a valid consultation fee.";
    }

    if (!["", "government", "private"].includes(data.workplace_type)) {
        return "Please select a valid workplace type.";
    }

    return null;
}

function fillProfileForm(profile) {
    document.getElementById("memberType").value = profile.member_type || "";
    document.getElementById("degree").value = profile.degree || "";
    document.getElementById("qualifications").value = profile.qualifications || "";
    document.getElementById("specialty").value = profile.specialty || "";
    document.getElementById("experience").value =
        profile.experience_years ?? "";
    document.getElementById("workplaceName").value =
        profile.workplace_name || "";
    document.getElementById("workplaceType").value =
        profile.workplace_type || "";
    document.getElementById("consultationFee").value =
        profile.consultation_fee ?? "";
    document.getElementById("assistantPhone").value =
        profile.assistant_phone || "";
    document.getElementById("availableTimes").value =
        profile.available_times || "";
}

async function loadExistingProfile() {
    try {
        const response = await fetch("/api/member/profile", {
            method: "GET",
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        if (response.status === 404) {
            profileExists = false;
            showMessage("Create your member profile.", "green");
            return;
        }

        const result = await response.json();

        if (response.status === 401) {
            localStorage.removeItem("authToken");
            localStorage.removeItem("currentUser");
            alert("Session expired. Please login again.");
            window.location.href = "login.html";
            return;
        }

        if (!response.ok) {
            showMessage(result.error || "Could not load profile.");
            return;
        }

        fillProfileForm(result);
        profileExists = true;
        showMessage("Existing profile loaded. You can update it.", "green");

    } catch (error) {
        console.error(error);
        showMessage("Cannot connect to server.");
    }
}

memberForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const profileData = getProfileData();
    const validationError = validateProfile(profileData);

    if (validationError) {
        showMessage(validationError);
        return;
    }

    const submitButton = memberForm.querySelector(
        'button[type="submit"], input[type="submit"]'
    );

    if (submitButton) {
        submitButton.disabled = true;
    }

    showMessage("Saving profile...", "blue");

    try {
        const response = await fetch("/api/member/profile", {
            method: profileExists ? "PUT" : "POST",
            headers: {
                "Content-Type": "application/json",
                "Authorization": "Bearer " + token
            },
            body: JSON.stringify(profileData)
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
            showMessage(result.error || "Could not save profile.");
            return;
        }

        profileExists = true;
        showMessage(
            "Profile saved successfully! Redirecting to dashboard...",
            "green"
        );

        setTimeout(() => {
            window.location.href = "member-dashboard.html";
        }, 1200);

    } catch (error) {
        console.error(error);
        showMessage("Cannot connect to server.");
    } finally {
        if (submitButton) {
            submitButton.disabled = false;
        }
    }
});

if (token) {
    loadExistingProfile();
}
