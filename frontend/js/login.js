const form = document.getElementById("loginForm");
const message = document.getElementById("loginMessage");
const loginButton = document.getElementById("loginButton");

form.addEventListener("submit", async function (event) {
    event.preventDefault();

    const email = document.getElementById("email").value.trim();
    const password = document.getElementById("password").value;

    if (!email || !password) {
        message.textContent = "Please enter email and password.";
        return;
    }

    loginButton.disabled = true;
    loginButton.textContent = "Logging in...";
    message.textContent = "";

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
            message.textContent = result.error || "Login failed.";
            return;
        }

        // Store the token for this frontend demo.
        localStorage.setItem("authToken", result.token);
        localStorage.setItem("currentUser", JSON.stringify(result.user));

        message.textContent = "Login successful!";
        message.style.color = "green";

        alert("Welcome, " + result.user.full_name + "!");

        window.location.href = "index.html";

    } catch (error) {
        console.error(error);
        message.textContent = "Cannot connect to server.";
    } finally {
        loginButton.disabled = false;
        loginButton.textContent = "Login";
    }
});