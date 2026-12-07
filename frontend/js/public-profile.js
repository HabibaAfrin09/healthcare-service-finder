const loadingSection = document.getElementById("profileLoading");
const errorSection = document.getElementById("profileError");
const errorMessage = document.getElementById("errorMessage");
const profileSection = document.getElementById("publicProfile");

const params = new URLSearchParams(window.location.search);
const profileID = params.get("id");

function setText(id, value, fallback = "Not provided") {
    const element = document.getElementById(id);
    element.textContent =
        value === null || value === undefined || value === ""
            ? fallback
            : value;
}

async function loadPublicProfile() {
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
    setText("district", data.district);
    setText("workplaceType", data.workplace_type);

    setText(
        "consultationFee",
        data.consultation_fee === null
            ? null
            : `৳${data.consultation_fee}`
    );

    setText("availableTimes", data.available_times);

    setText(
        "averageRating",
        `⭐ ${Number(data.average_rating).toFixed(1)} / 5`
    );

    setText("reviewCount", `(${data.review_count} reviews)`);

    const phoneLink = document.getElementById("assistantPhone");

    if (data.assistant_phone) {
        phoneLink.textContent = `Call Assistant: ${data.assistant_phone}`;
        phoneLink.href = `tel:${data.assistant_phone}`;
    } else {
        phoneLink.textContent = "Phone number not available";
        phoneLink.removeAttribute("href");
    }
}

async function loadReviews() {
    const reviewList = document.getElementById("reviewList");

    try {
        const response = await fetch(
            `/api/public/members/${encodeURIComponent(profileID)}/reviews`
        );

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || "Could not load reviews.");
        }

        reviewList.replaceChildren();

        if (!data.reviews || data.reviews.length === 0) {
            reviewList.textContent = "No reviews yet. Be the first to review!";
            return;
        }

        data.reviews.forEach((review) => {
            const item = document.createElement("div");
            item.className = "review-item";

            const name = document.createElement("strong");
            name.textContent = review.reviewer_name;

            const stars = document.createElement("div");
            stars.className = "review-stars";
            stars.textContent =
                "★".repeat(review.rating) + "☆".repeat(5 - review.rating);

            const comment = document.createElement("p");
            comment.textContent = review.comment || "No comment provided.";

            const date = document.createElement("p");
            date.className = "review-date";

            const parsedDate = new Date(review.created_at);
            date.textContent = Number.isNaN(parsedDate.getTime())
                ? ""
                : parsedDate.toLocaleDateString();

            item.append(name, stars, comment, date);
            reviewList.appendChild(item);
        });
    } catch (error) {
        reviewList.textContent = error.message;
    }
}

function setupReviewForm() {
    const form = document.getElementById("reviewForm");
    const notice = document.getElementById("reviewLoginNotice");

    const token = localStorage.getItem("authToken");
    let currentUser = null;

    try {
        currentUser = JSON.parse(localStorage.getItem("currentUser") || "null");
    } catch {
        currentUser = null;
    }

    if (token && currentUser && currentUser.role === "user") {
        form.hidden = false;
        notice.hidden = true;
    } else {
        form.hidden = true;
        notice.hidden = false;
    }

    form.addEventListener("submit", async (event) => {
        event.preventDefault();

        const message = document.getElementById("reviewMessage");
        const submitButton = document.getElementById("reviewSubmitButton");

        message.textContent = "";
        submitButton.disabled = true;

        const rating = Number(document.getElementById("reviewRating").value);
        const comment = document.getElementById("reviewComment").value.trim();

        try {
            const response = await fetch(
                `/api/public/members/${encodeURIComponent(profileID)}/reviews`,
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                        "Authorization": `Bearer ${token}`
                    },
                    body: JSON.stringify({ rating, comment })
                }
            );

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || "Could not submit review.");
            }

            message.textContent = "Review submitted successfully!";
            form.reset();

            await loadReviews();
            await loadPublicProfile();

        } catch (error) {
            message.textContent = error.message;
        } finally {
            submitButton.disabled = false;
        }
    });
}

function showError(message) {
    loadingSection.hidden = true;
    profileSection.hidden = true;
    errorMessage.textContent = message;
    errorSection.hidden = false;
}

async function initializeProfile() {
    if (!profileID || !/^[1-9]\d*$/.test(profileID)) {
        showError("Invalid member profile ID.");
        return;
    }

    try {
        await loadPublicProfile();
        loadingSection.hidden = true;
        profileSection.hidden = false;

        setupReviewForm();
        setupFavoriteButton();
        await loadReviews();

    } catch (error) {
        showError(error.message);
    }
}

initializeProfile();


// ===== FAVORITES =====

async function setupFavoriteButton() {
    const button = document.getElementById("favoriteButton");
    const message = document.getElementById("favoriteMessage");
    const token = localStorage.getItem("authToken");

    let currentUser = null;

    try {
        currentUser = JSON.parse(localStorage.getItem("currentUser") || "null");
    } catch {
        currentUser = null;
    }

    if (!token || !currentUser || currentUser.role !== "user") {
        return;
    }

    button.hidden = false;
    button.disabled = true;
    message.textContent = "Checking favorites...";

    let isFavorite = false;

    try {
        const response = await fetch("/api/favorites", {
            headers: { "Authorization": "Bearer " + token }
        });

        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not check favorites.");
        }

        isFavorite = result.some(item => Number(item.member_id) === Number(profileID));
        button.textContent = isFavorite ? "Remove from Favorites" : "Save to Favorites";
        message.textContent = "";
    } catch (error) {
        message.textContent = error.message;
        button.hidden = true;
        return;
    } finally {
        button.disabled = false;
    }

    button.addEventListener("click", async function () {
        button.disabled = true;
        message.textContent = "Please wait...";

        try {
            const response = await fetch(
                `/api/favorites/${encodeURIComponent(profileID)}`,
                {
                    method: isFavorite ? "DELETE" : "POST",
                    headers: { "Authorization": "Bearer " + token }
                }
            );

            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.error || "Favorite update failed.");
            }

            isFavorite = !isFavorite;
            button.textContent = isFavorite ? "Remove from Favorites" : "Save to Favorites";
            message.textContent = result.message || "Favorites updated.";
        } catch (error) {
            message.textContent = error.message;
        } finally {
            button.disabled = false;
        }
    });
}
