
const token = localStorage.getItem("authToken");

const verificationList = document.getElementById("verificationList");
const pendingCount = document.getElementById("pendingCount");
const adminMessage = document.getElementById("adminMessage");
const refreshBtn = document.getElementById("refreshBtn");

function showMessage(message, type = "info") {
    adminMessage.textContent = message;
    adminMessage.className = "admin-message " + type;
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, char => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    })[char]);
}

function formatDate(value) {
    if (!value) return "—";

    const date = new Date(value);

    return isNaN(date.getTime())
        ? "—"
        : date.toLocaleString();
}

function showValue(value) {
    return value === null || value === undefined || value === ""
        ? "—"
        : escapeHTML(value);
}

async function loadVerifications() {
    if (!token) {
        alert("Please login first.");
        window.location.href = "login.html";
        return;
    }

    verificationList.innerHTML =
        '<p class="admin-loading">Loading applications...</p>';

    showMessage("");

    try {
        const response = await fetch("/api/admin/verifications", {
            method: "GET",
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        const result = await response.json();

        if (response.status === 401) {
            localStorage.removeItem("authToken");
            localStorage.removeItem("currentUser");

            alert("Session expired. Please login again.");
            window.location.href = "login.html";
            return;
        }

        if (response.status === 403) {
            showMessage(
                "Access denied. Only administrators can access this page.",
                "error"
            );
            verificationList.innerHTML = "";
            return;
        }

        if (!response.ok) {
            throw new Error(result.error || "Could not load applications.");
        }

        const applications = result.verifications || [];

        pendingCount.textContent = result.count ?? applications.length;

        if (applications.length === 0) {
            verificationList.innerHTML = `
                <div class="admin-empty">
                    <h3>No Pending Applications</h3>
                    <p>There are currently no member verification requests.</p>
                </div>
            `;
            return;
        }

        verificationList.innerHTML = applications
            .map(profile => createProfileCard(profile))
            .join("");

    } catch (error) {
        console.error(error);

        verificationList.innerHTML = "";
        showMessage(error.message || "Cannot connect to server.", "error");
    }
}

function createProfileCard(profile) {
    const id = Number(profile.profile_id);

    return `
        <article class="verification-card">

            <div class="verification-card-heading">
                <div>
                    <h3>${showValue(profile.full_name)}</h3>
                    <p>${showValue(profile.member_type)}</p>
                </div>

                <span class="status-badge pending">
                    Pending
                </span>
            </div>

            <div class="verification-details">

                <div>
                    <strong>Email</strong>
                    <span>${showValue(profile.email)}</span>
                </div>

                <div>
                    <strong>Phone</strong>
                    <span>${showValue(profile.phone)}</span>
                </div>

                <div>
                    <strong>Degree</strong>
                    <span>${showValue(profile.degree)}</span>
                </div>

                <div>
                    <strong>Qualifications</strong>
                    <span>${showValue(profile.qualifications)}</span>
                </div>

                <div>
                    <strong>Specialty</strong>
                    <span>${showValue(profile.specialty)}</span>
                </div>

                <div>
                    <strong>Experience</strong>
                    <span>${showValue(profile.experience_years)} years</span>
                </div>

                <div>
                    <strong>Workplace</strong>
                    <span>${showValue(profile.workplace_name)}</span>
                </div>

                <div>
                    <strong>Workplace Type</strong>
                    <span>${showValue(profile.workplace_type)}</span>
                </div>

                <div>
                    <strong>Consultation Fee</strong>
                    <span>${profile.consultation_fee
                        ? "৳" + showValue(profile.consultation_fee)
                        : "—"}</span>
                </div>

                <div>
                    <strong>Assistant Phone</strong>
                    <span>${showValue(profile.assistant_phone)}</span>
                </div>

                <div>
                    <strong>Available Times</strong>
                    <span>${showValue(profile.available_times)}</span>
                </div>

                <div>
                    <strong>Uploaded Documents</strong>
                    <span>${showValue(profile.document_count)}</span>
                </div>

            </div>

            <div class="admin-documents">
                <h4>Verification Documents</h4>

                <button
                    class="admin-document-btn"
                    onclick="loadDocuments(${id})">
                    Load Documents
                </button>

                <div id="documents-${id}" class="document-list"></div>
            </div>

            <div class="verification-actions">

                <button
                    class="approve-btn"
                    onclick="updateVerification(${id}, 'approved')">
                    Approve
                </button>

                <button
                    class="reject-btn"
                    onclick="updateVerification(${id}, 'rejected')">
                    Reject
                </button>

            </div>

        </article>
    `;
}

async function loadDocuments(profileID) {
    const container = document.getElementById(
        "documents-" + profileID
    );

    container.innerHTML = "<p>Loading documents...</p>";

    try {
        const response = await fetch(
            `/api/admin/verifications/${profileID}/documents`,
            {
                method: "GET",
                headers: {
                    "Authorization": "Bearer " + token
                }
            }
        );

        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not load documents.");
        }

        const documents = result.documents || [];

        if (documents.length === 0) {
            container.innerHTML = "<p>No documents uploaded.</p>";
            return;
        }

        container.innerHTML = documents.map(doc => `
            <div class="document-item">

                <div>
                    <strong>${showValue(doc.document_type)}</strong>
                    <small>Uploaded: ${formatDate(doc.uploaded_at)}</small>
                </div>

                <div class="document-actions">

                    <button
                        class="view-document-btn"
                        onclick="openDocument(${Number(doc.id)})">
                        View
                    </button>

                    <button
                        class="download-document-btn"
                        onclick="downloadDocument(${Number(doc.id)})">
                        Download
                    </button>

                </div>

            </div>
        `).join("");

    } catch (error) {
        console.error(error);
        container.textContent = error.message;
    }
}

async function getDocumentBlob(documentID) {
    const response = await fetch(
        `/api/admin/documents/${documentID}`,
        {
            method: "GET",
            headers: {
                "Authorization": "Bearer " + token
            }
        }
    );

    if (!response.ok) {
        let message = "Could not retrieve document.";

        try {
            const result = await response.json();
            message = result.error || message;
        } catch (_) {
            // Keep the default message.
        }

        throw new Error(message);
    }

    return await response.blob();
}

async function openDocument(documentID) {
    // Open a blank tab immediately to reduce popup-blocking issues.
    const previewWindow = window.open("about:blank", "_blank");

    try {
        const blob = await getDocumentBlob(documentID);
        const fileURL = URL.createObjectURL(blob);

        if (previewWindow) {
            previewWindow.location.href = fileURL;
        } else {
            const link = document.createElement("a");
            link.href = fileURL;
            link.target = "_blank";
            link.rel = "noopener";
            link.click();
        }

        setTimeout(() => URL.revokeObjectURL(fileURL), 60000);

    } catch (error) {
        if (previewWindow) previewWindow.close();
        alert(error.message);
    }
}

async function downloadDocument(documentID) {
    try {
        const blob = await getDocumentBlob(documentID);
        const fileURL = URL.createObjectURL(blob);

        const link = document.createElement("a");
        link.href = fileURL;
        link.download = `member-document-${documentID}`;
        document.body.appendChild(link);
        link.click();
        link.remove();

        setTimeout(() => URL.revokeObjectURL(fileURL), 60000);

    } catch (error) {
        alert(error.message);
    }
}

async function updateVerification(profileID, status) {
    const confirmed = confirm(
        `Are you sure you want to ${status} this member?`
    );

    if (!confirmed) return;

    try {
        const response = await fetch(
            `/api/admin/verifications/${profileID}`,
            {
                method: "PUT",
                headers: {
                    "Authorization": "Bearer " + token,
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({
                    status: status
                })
            }
        );

        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not update verification.");
        }

        showMessage(
            `Member verification ${status} successfully.`,
            "success"
        );

        await loadVerifications();

    } catch (error) {
        console.error(error);
        showMessage(error.message, "error");
    }
}

refreshBtn.addEventListener("click", loadVerifications);

loadVerifications();
