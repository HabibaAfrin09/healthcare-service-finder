
const demoProfile = {
    full_name: "Demo Healthcare Member",
    member_type: "doctor",
    degree: "MBBS",
    qualifications: "FCPS",
    specialty: "Cardiology",
    experience_years: 5,
    workplace_name: "Demo Medical Center",
    workplace_type: "private",
    consultation_fee: 500,
    assistant_phone: "01712345678",
    available_times: "Sunday - Thursday, 5 PM - 9 PM",
    verification_status: "pending"
};

function showValue(id, value) {
    document.getElementById(id).textContent =
        value === null || value === undefined || value === ""
            ? "â€”"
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
    showValue("displayWorkplaceType", profile.workplace_type);

    showValue(
        "displayFee",
        profile.consultation_fee == null
            ? null
            : "à§³" + profile.consultation_fee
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
