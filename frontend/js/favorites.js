document.addEventListener("DOMContentLoaded", loadFavorites);

async function loadFavorites() {
    const list = document.getElementById("favoritesList");
    const message = document.getElementById("favoritesMessage");

    const token = localStorage.getItem("authToken");
    let currentUser = null;

    try {
        currentUser = JSON.parse(localStorage.getItem("currentUser") || "null");
    } catch {
        currentUser = null;
    }

    if (!token || !currentUser || currentUser.role !== "user") {
        message.textContent = "Please login with a regular user account to view your favorites.";
        return;
    }

    try {
        const response = await fetch("/api/favorites", {
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not load favorites.");
        }

        list.replaceChildren();

        if (!Array.isArray(result) || result.length === 0) {
            message.textContent = "You have not saved any healthcare professionals yet.";
            return;
        }

        message.textContent = "You have saved " + result.length + " professional(s).";

        result.forEach(function (member) {
            const card = document.createElement("div");
            card.className = "card";

            const name = document.createElement("h3");
            name.textContent = member.full_name || "Healthcare Professional";

            const details = document.createElement("p");
            details.textContent = [
                member.member_type,
                member.specialty,
                member.workplace_name
            ].filter(Boolean).join(" | ");

            const link = document.createElement("a");
            link.href = "/public-profile.html?id=" + encodeURIComponent(member.member_id);
            link.textContent = "View Profile";

            card.append(name, details, link);
            list.appendChild(card);
        });

    } catch (error) {
        message.textContent = error.message;
    }
}
