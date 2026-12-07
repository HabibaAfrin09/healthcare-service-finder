(function () {
    const token = localStorage.getItem("authToken");
    const nav = document.querySelector("nav");

    let currentUser = null;

    try {
        currentUser = JSON.parse(localStorage.getItem("currentUser") || "null");
    } catch {
        currentUser = null;
    }

    if (!nav) return;

    const navLinks = nav.querySelector(".nav-links");

    if (token && currentUser && navLinks) {
        if (currentUser.role === "user") {
            const favoritesLink = document.createElement("a");
            favoritesLink.href = "/favorites.html";
            favoritesLink.textContent = "My Favorites";
            navLinks.appendChild(favoritesLink);
        }

        navLinks.querySelectorAll(".auth-link").forEach(function (link) {
            link.style.display = "none";
        });
    }

    if (!token || document.getElementById("globalLogoutButton")) {
        return;
    }

    const button = document.createElement("button");
    button.id = "globalLogoutButton";
    button.type = "button";
    button.textContent = "Logout";

    button.style.cssText =
        "padding:10px 16px;background:#dc2626;color:white;" +
        "border:0;border-radius:7px;cursor:pointer;" +
        "font-size:14px;font-weight:600;";

    if (navLinks) {
        navLinks.appendChild(button);
    } else {
        nav.appendChild(button);
    }

    button.addEventListener("click", function () {
        localStorage.removeItem("authToken");
        localStorage.removeItem("currentUser");
        window.location.href = "/login.html";
    });
})();
