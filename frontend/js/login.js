const loginForm = document.getElementById("loginForm");
const loginMessage = document.getElementById("loginMessage");

loginForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const email = document.getElementById("email").value.trim();
    const password = document.getElementById("password").value;

    loginMessage.style.color = "black";
    loginMessage.textContent = "Logging in...";

    try {
        const response = await fetch("/api/login", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ email, password })
        });

        const result = await response.json();

        if (!response.ok) {
            loginMessage.style.color = "red";
            loginMessage.textContent = result.error || "Login failed.";
            return;
        }

        localStorage.setItem("authToken", result.token);
        localStorage.setItem("currentUser", JSON.stringify(result.user));

        loginMessage.style.color = "green";
        loginMessage.textContent = "Login successful!";

        if (result.user.role === "admin") {
            window.location.href = "/admin-verification.html";
        } else if (result.user.role === "member") {
            window.location.href = "/member-dashboard.html";
        } else {
            window.location.href = "/";
        }
    } catch (error) {
        console.error(error);
        loginMessage.style.color = "red";
        loginMessage.textContent = "Cannot connect to server.";
    }
});


