

const form = document.getElementById("registerForm");

form.addEventListener("submit", async function (event) {
    event.preventDefault();

    const fullName = document.getElementById("name").value.trim();
    const email = document.getElementById("email").value.trim();
    const phone = document.getElementById("phone").value.trim();
    const role = document.getElementById("role").value;
    const password = document.getElementById("password").value;
    const confirmPassword = document.getElementById("confirmPassword").value;

    if (!fullName || !email || !phone || !role ||
        !password || !confirmPassword) {
        alert("Please fill in all fields.");
        return;
    }

    if (!/^01[0-9]{9}$/.test(phone)) {
        alert("Enter a valid 11-digit Bangladeshi phone number.");
        return;
    }

    if (password.length < 8) {
        alert("Password must be at least 8 characters.");
        return;
    }

    if (password !== confirmPassword) {
        alert("Passwords do not match.");
        return;
    }

    const userData = {
        full_name: fullName,
        email: email,
        phone: phone,
        role: role,
        password: password
    };

    try {
        const response = await fetch("/api/register", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify(userData)
        });

        const result = await response.json();

        if (response.ok) {
            alert(result.message);
            form.reset();
        } else {
            alert(result.error || "Registration failed.");
        }

    } catch (error) {
        console.error(error);
        alert("Cannot connect to server.");
    }
});
