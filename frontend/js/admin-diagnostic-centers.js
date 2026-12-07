const token = localStorage.getItem("authToken");

const message = document.getElementById("diagnosticAdminMessage");
const centerForm = document.getElementById("centerForm");
const testForm = document.getElementById("testForm");
const centerList = document.getElementById("diagnosticCenterList");
const testCenter = document.getElementById("testCenter");

let editingCenterID = null;
let centers = [];

function showMessage(text, type = "info") {
    message.textContent = text;
    message.style.color = type === "error" ? "red" :
        type === "success" ? "green" : "black";
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, c => ({
        "&": "&amp;", "<": "&lt;", ">": "&gt;",
        '"': "&quot;", "'": "&#39;"
    })[c]);
}

async function apiRequest(url, options = {}) {
    const response = await fetch(url, {
        ...options,
        headers: {
            "Authorization": "Bearer " + token,
            ...(options.body ? {"Content-Type": "application/json"} : {}),
            ...(options.headers || {})
        }
    });

    let result = {};
    try { result = await response.json(); } catch (_) {}

    if (response.status === 401) {
        localStorage.removeItem("authToken");
        localStorage.removeItem("currentUser");
        alert("Session expired. Please login again.");
        window.location.href = "login.html";
        throw new Error("Session expired.");
    }

    if (response.status === 403) {
        throw new Error("Access denied. Only administrators can use this page.");
    }

    if (!response.ok) {
        throw new Error(result.error || "Request failed.");
    }

    return result;
}

function normalizeCenters(result) {
    if (Array.isArray(result)) return result;
    return result.centers || result.diagnostic_centers ||
        result.diagnosticCenters || result.data || [];
}

async function loadCenters() {
    centerList.textContent = "Loading centers...";

    try {
        const result = await apiRequest("/api/diagnostic-centers");
        centers = normalizeCenters(result);
        renderCenters();
        populateCenterSelect();
    } catch (error) {
        centerList.textContent = error.message;
        showMessage(error.message, "error");
    }
}

function renderCenters() {
    if (!centers.length) {
        centerList.innerHTML = "<p>No diagnostic centers added yet.</p>";
        return;
    }

    centerList.innerHTML = centers.map(center => `
        <article class="diagnostic-card">
            <h4>${escapeHTML(center.name)}</h4>
            <p><strong>Address:</strong> ${escapeHTML(center.address)}</p>
            <p><strong>District:</strong> ${escapeHTML(center.district || "Not provided")}</p>
            <p><strong>Phone:</strong> ${escapeHTML(center.phone || "Not provided")}</p>
            <p><strong>Email:</strong> ${escapeHTML(center.email || "Not provided")}</p>
            <p>${escapeHTML(center.description || "")}</p>
            <button type="button" data-edit-id="${Number(center.id)}">Edit Center</button>
        </article>
    `).join("");

    centerList.querySelectorAll("[data-edit-id]").forEach(button => {
        button.addEventListener("click", () => {
            editCenter(Number(button.dataset.editId));
        });
    });
}

function populateCenterSelect() {
    testCenter.innerHTML = '<option value="">Select a center</option>';

    centers.forEach(center => {
        const option = document.createElement("option");
        option.value = center.id;
        option.textContent = center.name;
        testCenter.appendChild(option);
    });
}

function editCenter(id) {
    const center = centers.find(item => Number(item.id) === id);
    if (!center) return;

    editingCenterID = id;

    document.getElementById("centerName").value = center.name || "";
    document.getElementById("centerAddress").value = center.address || "";
    document.getElementById("centerDistrict").value = center.district || "";
    document.getElementById("centerPhone").value = center.phone || "";
    document.getElementById("centerEmail").value = center.email || "";
    document.getElementById("centerDescription").value = center.description || "";

    document.getElementById("centerFormTitle").textContent = "Edit Diagnostic Center";
    document.getElementById("centerSaveButton").textContent = "Update Center";
    document.getElementById("cancelEditButton").hidden = false;

    window.scrollTo({top: 0, behavior: "smooth"});
}

function resetCenterForm() {
    editingCenterID = null;
    centerForm.reset();
    document.getElementById("centerFormTitle").textContent = "Add Diagnostic Center";
    document.getElementById("centerSaveButton").textContent = "Add Center";
    document.getElementById("cancelEditButton").hidden = true;
}

centerForm.addEventListener("submit", async event => {
    event.preventDefault();

    const data = {
        name: document.getElementById("centerName").value.trim(),
        address: document.getElementById("centerAddress").value.trim(),
        district: document.getElementById("centerDistrict").value.trim(),
        phone: document.getElementById("centerPhone").value.trim(),
        email: document.getElementById("centerEmail").value.trim(),
        description: document.getElementById("centerDescription").value.trim()
    };

    try {
        const editing = editingCenterID !== null;
        const url = editing
            ? `/api/admin/diagnostic-centers/${editingCenterID}`
            : "/api/admin/diagnostic-centers";

        await apiRequest(url, {
            method: editing ? "PUT" : "POST",
            body: JSON.stringify(data)
        });

        showMessage(
            editing ? "Diagnostic center updated successfully." :
                "Diagnostic center added successfully.",
            "success"
        );

        resetCenterForm();
        await loadCenters();
    } catch (error) {
        showMessage(error.message, "error");
    }
});

document.getElementById("cancelEditButton").addEventListener("click", resetCenterForm);

testForm.addEventListener("submit", async event => {
    event.preventDefault();

    const id = testCenter.value;
    if (!id) {
        showMessage("Please select a diagnostic center.", "error");
        return;
    }

    const price = Number(document.getElementById("testPrice").value);

    if (!Number.isFinite(price) || price < 0 || price > 99999999.99) {
        showMessage("Please enter a valid non-negative price.", "error");
        return;
    }

    const data = {
        test_name: document.getElementById("testName").value.trim(),
        description: document.getElementById("testDescription").value.trim(),
        price: price
    };

    try {
        const result = await apiRequest(
            `/api/admin/diagnostic-centers/${id}/tests`,
            {method: "POST", body: JSON.stringify(data)}
        );

        showMessage(result.message || "Test price saved successfully.", "success");
        testForm.reset();
    } catch (error) {
        showMessage(error.message, "error");
    }
});

document.getElementById("refreshCenters").addEventListener("click", loadCenters);

if (!token) {
    alert("Please login as an administrator.");
    window.location.href = "login.html";
} else {
    const user = JSON.parse(localStorage.getItem("currentUser") || "{}");

    if (user.role && user.role !== "admin") {
        showMessage("Access denied. Only administrators can use this page.", "error");
    } else {
        loadCenters();
    }
}
