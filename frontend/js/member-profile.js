const memberForm = document.getElementById("memberProfileForm");
const memberMessage = document.getElementById("memberMessage");

const token = localStorage.getItem("authToken");

let profileExists = false;

function setMessage(message, color = "black") {
    memberMessage.textContent = message;
    memberMessage.style.color = color;
}

async function loadExistingProfile() {
    if (!token) {
        setMessage("Please login first.", "red");
        return;
    }

    try {
        const response = await fetch("/api/member/profile", {
            method: "GET",
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        if (response.status === 404) {
            profileExists = false;
            document.querySelector("#memberProfileForm button[type='submit']")
                .textContent = "Create Member Profile";
            return;
        }

        const result = await response.json();

        if (!response.ok) {
            setMessage(result.error || "Could not load profile.", "red");
            return;
        }

        profileExists = true;

        document.getElementById("memberType").value = result.member_type || "";
        document.getElementById("degree").value = result.degree || "";
        document.getElementById("qualifications").value = result.qualifications || "";
        document.getElementById("specialty").value = result.specialty || "";
        document.getElementById("experience").value = result.experience_years ?? 0;
        document.getElementById("workplaceName").value = result.workplace_name || "";
        document.getElementById("district").value = result.district || '';
        document.getElementById("workplaceType").value = result.workplace_type || "";
        document.getElementById("consultationFee").value =
            result.consultation_fee ?? "";
        document.getElementById("assistantPhone").value = result.assistant_phone || "";
        document.getElementById("availableTimes").value = result.available_times || "";

        document.querySelector("#memberProfileForm button[type='submit']")
            .textContent = "Update Member Profile";

        document.querySelector(".member-section h2").textContent =
            "Edit Member Profile";

        setMessage(
            "Current verification status: " +
            (result.verification_status || "unknown"),
            "black"
        );

    } catch (error) {
        console.error(error);
        setMessage("Cannot connect to server.", "red");
    }
}

memberForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    if (!token) {
        setMessage("Please login first.", "red");
        return;
    }

    const experienceValue = document.getElementById("experience").value;
    const experience = Number(experienceValue);

    const memberType = document.getElementById("memberType").value;
    const assistantPhone = document.getElementById("assistantPhone").value.trim();
    const feeValue = document.getElementById("consultationFee").value;

    if (!["doctor", "nurse", "midwife"].includes(memberType)) {
        setMessage("Please select a valid member type.", "red");
        return;
    }

    if (experienceValue === "" || !Number.isInteger(experience) ||
        experience < 0 || experience > 80) {
        setMessage("Enter valid experience (0-80 years).", "red");
        return;
    }

    if (assistantPhone && !/^01[0-9]{9}$/.test(assistantPhone)) {
        setMessage("Enter a valid 11-digit assistant phone number.", "red");
        return;
    }

    const fee = feeValue === "" ? null : Number(feeValue);

    if (fee !== null && (!Number.isFinite(fee) || fee < 0 ||
        fee > 99999999.99)) {
        setMessage("Enter a valid consultation fee.", "red");
        return;
    }

    const profileData = {
        member_type: memberType,
        degree: document.getElementById("degree").value.trim(),
        qualifications: document.getElementById("qualifications").value.trim(),
        specialty: document.getElementById("specialty").value.trim(),
        experience_years: experience,
        workplace_name: document.getElementById("workplaceName").value.trim(),
        district: document.getElementById("district").value.trim(),
        workplace_type: document.getElementById("workplaceType").value,
        consultation_fee: fee,
        assistant_phone: assistantPhone,
        available_times: document.getElementById("availableTimes").value.trim()
    };

    setMessage("Saving profile...", "black");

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

        if (!response.ok) {
            setMessage(result.error || "Could not save profile.", "red");
            return;
        }

        if (!profileExists) {
            profileExists = true;
        }

        setMessage(
            result.message || "Profile saved successfully.",
            "green"
        );

        document.querySelector(".member-section h2").textContent =
            "Edit Member Profile";

        document.querySelector("#memberProfileForm button[type='submit']")
            .textContent = "Update Member Profile";

    } catch (error) {
        console.error(error);
        setMessage("Cannot connect to server.", "red");
    }
});

loadExistingProfile();

