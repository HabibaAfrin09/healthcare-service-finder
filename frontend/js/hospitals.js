const hospitalForm = document.getElementById("hospitalSearchForm");
const hospitalQuery = document.getElementById("hospitalQuery");
const hospitalType = document.getElementById("hospitalType");
const hospitalResults = document.getElementById("hospitalResults");
const hospitalMessage = document.getElementById("hospitalMessage");

function createHospitalElement(hospital) {
    const card = document.createElement("article");
    card.className = "hospital-card";

    const name = document.createElement("h3");
    name.textContent = hospital.name;

    const type = document.createElement("span");
    type.className = "hospital-type";
    type.textContent = hospital.hospital_type === "government"
        ? "Government Hospital"
        : "Private Hospital";

    card.append(name, type);

    const fields = [
        ["Address", hospital.address],
        ["Phone", hospital.phone],
        ["Email", hospital.email],
        ["Emergency phone", hospital.emergency_phone],
        ["Description", hospital.description]
    ];

    fields.forEach(([label, value]) => {
        if (!value) return;

        const paragraph = document.createElement("p");
        const strong = document.createElement("strong");
        strong.textContent = label + ": ";
        paragraph.append(strong, document.createTextNode(value));
        card.appendChild(paragraph);
    });

    return card;
}

async function loadHospitals() {
    hospitalMessage.textContent = "Loading hospitals...";
    hospitalResults.replaceChildren();

    const params = new URLSearchParams();

    if (hospitalQuery.value.trim()) {
        params.set("q", hospitalQuery.value.trim());
    }

    if (hospitalType.value) {
        params.set("hospital_type", hospitalType.value);
    }

    try {
        const response = await fetch("/api/hospitals?" + params.toString());
        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || "Could not load hospitals");
        }

        if (data.length === 0) {
            hospitalMessage.textContent = "No hospitals found.";
            return;
        }

        data.forEach(hospital => {
            hospitalResults.appendChild(createHospitalElement(hospital));
        });

        hospitalMessage.textContent = data.length + " hospital(s) found.";
    } catch (error) {
        hospitalMessage.textContent = error.message;
    }
}

hospitalForm.addEventListener("submit", event => {
    event.preventDefault();
    loadHospitals();
});

loadHospitals();