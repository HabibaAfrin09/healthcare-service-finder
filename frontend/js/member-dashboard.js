
function showValue(id, value) {
    document.getElementById(id).textContent =
        value === null || value === undefined || value === ""
            ? "Not provided"
            : value;
}

function loadDashboard(profile) {
    showValue("displayName", profile.full_name);
    showValue("displayType", profile.member_type);
    showValue("displayDegree", profile.degree);
    showValue("displayQualifications", profile.qualifications);
    showValue("displaySpecialty", profile.specialty);
    showValue("displayExperience", profile.experience_years + " years");
    showValue("displayWorkplace", profile.workplace_name);
    showValue("displayDistrict", profile.district);
    showValue("displayWorkplaceType", profile.workplace_type);

    showValue("displayFee",
        profile.consultation_fee == null
            ? null
            : "\u09F3" + profile.consultation_fee
    );

    showValue("displayPhone", profile.assistant_phone);
    showValue("displayTimes", profile.available_times);

    const status = document.getElementById("verificationStatus");
    const allowedStatuses = ["pending", "approved", "rejected"];
    const currentStatus = allowedStatuses.includes(profile.verification_status)
        ? profile.verification_status
        : "pending";

    status.className = "status-badge " + currentStatus;
    status.textContent =
        "Verification " +
        currentStatus.charAt(0).toUpperCase() +
        currentStatus.slice(1);
}





// Load the logged-in member's real profile
async function loadMyProfile() {
    const token = localStorage.getItem("authToken");

    if (!token) {
        window.location.href = "/login.html";
        return;
    }

    try {
        const response = await fetch("/api/member/profile", {
            headers: {
                "Authorization": "Bearer " + token
            }
        });

        const result = await response.json();

        if (!response.ok) {
            if (response.status === 404) {
                window.location.href = "/member-profile.html";
                return;
            }

            throw new Error(result.error || "Could not load profile.");
        }

        const profile = result.profile || result;
        loadDashboard(profile);

    } catch (error) {
        console.error("Profile loading error:", error);
        const status = document.getElementById("verificationStatus");
        if (status) {
            status.textContent = error.message;
        }
    }
}

document.addEventListener("DOMContentLoaded", loadMyProfile);

// ===== MEMBER VERIFICATION DOCUMENTS =====

const documentToken = localStorage.getItem("authToken");
const documentForm = document.getElementById("documentUploadForm");
const documentMessage = document.getElementById("documentMessage");
const documentList = document.getElementById("documentList");

function showDocumentMessage(message, color) {
    documentMessage.textContent = message;
    documentMessage.style.color = color;
}

async function loadMemberDocuments() {
    if (!documentToken) {
        documentList.textContent = "Please login first.";
        return;
    }

    try {
        const response = await fetch("/api/member/documents", {
            headers: {
                "Authorization": "Bearer " + documentToken
            }
        });

        const result = await response.json();

        if (!response.ok) {
            documentList.textContent = result.error || "Could not load documents.";
            return;
        }

        documentList.replaceChildren();

        if (!result.documents || result.documents.length === 0) {
            documentList.textContent = "No documents uploaded yet.";
            return;
        }

        result.documents.forEach(function (doc) {
            const item = document.createElement("p");
            item.textContent =
                doc.document_type + " - " + (doc.uploaded_at || "Uploaded");
            documentList.appendChild(item);
        });

    } catch (error) {
        console.error(error);
        documentList.textContent = "Could not connect to server.";
    }
}

if (documentForm) {
    documentForm.addEventListener("submit", async function (event) {
        event.preventDefault();

        if (!documentToken) {
            showDocumentMessage("Please login first.", "red");
            return;
        }

        const fileInput = document.getElementById("documentFile");
        const file = fileInput.files[0];
        const documentType = document.getElementById("documentType").value;

        if (!file) {
            showDocumentMessage("Please select a document.", "red");
            return;
        }

        if (file.size > 5 * 1024 * 1024) {
            showDocumentMessage("File size must not exceed 5 MB.", "red");
            return;
        }

        const allowedExtensions = /\.(pdf|jpg|jpeg|png)$/i;
        if (!allowedExtensions.test(file.name)) {
            showDocumentMessage("Only PDF, JPG and PNG files are allowed.", "red");
            return;
        }

        const formData = new FormData();
        formData.append("document_type", documentType);
        formData.append("file", file);

        showDocumentMessage("Uploading document...", "black");

        try {
            const response = await fetch("/api/member/documents", {
                method: "POST",
                headers: {
                    "Authorization": "Bearer " + documentToken
                },
                body: formData
            });

            const result = await response.json();

            if (!response.ok) {
                showDocumentMessage(result.error || "Upload failed.", "red");
                return;
            }

            showDocumentMessage(
                result.message || "Document uploaded successfully.",
                "green"
            );

            documentForm.reset();
            await loadMemberDocuments();

        } catch (error) {
            console.error(error);
            showDocumentMessage("Cannot connect to server.", "red");
        }
    });
}

loadMemberDocuments();



// ===== SAVED PROFESSIONALS =====

async function loadSavedProfessionals() {
    const list = document.getElementById("savedProfessionalsList");
    const token = localStorage.getItem("authToken");

    if (!list) return;

    if (!token) {
        list.textContent = "Please login first.";
        return;
    }

    try {
        const response = await fetch("/api/favorites", {
            headers: { "Authorization": "Bearer " + token }
        });

        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not load saved professionals.");
        }

        list.replaceChildren();

        if (!Array.isArray(result) || result.length === 0) {
            list.textContent = "You have not saved any professionals yet.";
            return;
        }

        result.forEach(function (member) {
            const card = document.createElement("div");
            card.className = "saved-professional-item";

            const name = document.createElement("h3");
            name.textContent = member.full_name;

            const details = document.createElement("p");
            details.textContent =
                [member.member_type, member.specialty, member.workplace_name]
                    .filter(Boolean)
                    .join(" | ");

            const link = document.createElement("a");
            link.href = "/public-profile.html?id=" + encodeURIComponent(member.member_id);
            link.textContent = "View Profile";

            card.append(name, details, link);
            list.appendChild(card);
        });

    } catch (error) {
        list.textContent = error.message;
    }
}

document.addEventListener("DOMContentLoaded", loadSavedProfessionals);

