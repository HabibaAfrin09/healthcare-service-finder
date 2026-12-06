
const loadingSection = document.getElementById("profileLoading");
const errorSection = document.getElementById("profileError");
const errorMessage = document.getElementById("errorMessage");
const profileSection = document.getElementById("publicProfile");

function setText(id, value, fallback = "Not provided") {
    document.getElementById(id).textContent =
        value === null || value === undefined || value === ""
            ? fallback
            : value;
}

async function loadPublicProfile() {
    const params = new URLSearchParams(window.location.search);
    const profileID = params.get("id");

    if (!profileID || !/^[1-9]\d*$/.test(profileID)) {
        showError("Invalid member profile ID.");
        return;
    }

    try {
        const response = await fetch(
            `/api/public/members/${encodeURIComponent(profileID)}`
        );

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || "Could not load profile.");
        }

        setText("fullName", data.full_name);
        setText("memberType", data.member_type);
        setText("degree", data.degree);
        setText("qualifications", data.qualifications);
        setText("specialty", data.specialty);
        setText("experience", `${data.experience_years} years`);
        setText("workplace", data.workplace_name);
        setText("workplaceType", data.workplace_type);
        setText(
            "consultationFee",
            data.consultation_fee === null
                ? null
                : `৳${data.consultation_fee}`
        );
        setText("availableTimes", data.available_times);

        const rating = Number(data.average_rating);
        setText(
            "averageRating",
            `⭐ ${rating.toFixed(1)} / 5`
        );
        setText(
            "reviewCount",
            `(${data.review_count} reviews)`
        );

        const phoneLink = document.getElementById("assistantPhone");

        if (data.assistant_phone) {
            phoneLink.textContent = `Call Assistant: ${data.assistant_phone}`;
            phoneLink.href = `tel:${data.assistant_phone}`;
        } else {
            phoneLink.textContent = "Phone number not available";
            phoneLink.removeAttribute("href");
        }

        loadingSection.hidden = true;
        profileSection.hidden = false;

    } catch (error) {
        showError(error.message);
    }
}

function showError(message) {
    loadingSection.hidden = true;
    profileSection.hidden = true;
    errorMessage.textContent = message;
    errorSection.hidden = false;
}

loadPublicProfile();
