(function () {
    const token = localStorage.getItem("authToken");
    const nav = document.querySelector("nav");

    let currentUser = null;

    try {
        currentUser = JSON.parse(localStorage.getItem("currentUser") || "null");
    } catch {
        currentUser = null;
    }

    const navLinks = nav ? nav.querySelector(".nav-links") : null;

    if (token && currentUser && navLinks) {
        if (currentUser.role === "user" &&
            !navLinks.querySelector('a[href="/favorites.html"]')) {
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
    } else if (nav) {
        nav.appendChild(button);
    } else {
        button.style.cssText +=
            "position:fixed;top:15px;right:20px;z-index:9999;" +
            "box-shadow:0 2px 8px rgba(0,0,0,0.2);";
        document.body.appendChild(button);
    }

    button.addEventListener("click", function () {
        localStorage.removeItem("authToken");
        localStorage.removeItem("currentUser");
        window.location.href = "/login.html";
    });
})();
