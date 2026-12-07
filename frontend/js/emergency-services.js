const results = document.getElementById("emergencyResults");
const message = document.getElementById("emergencyMessage");
const form = document.getElementById("emergencySearchForm");

function makeElement(tag, text, className) {
    const element = document.createElement(tag);
    element.textContent = text || "";
    if (className) element.className = className;
    return element;
}

function renderEmergencyServices(services) {
    results.replaceChildren();

    if (!services.length) {
        message.textContent = "No emergency services found.";
        return;
    }

    message.textContent = `${services.length} service(s) found.`;

    services.forEach(service => {
        const card = makeElement("article", "", "card");
        const title = makeElement("h3", service.service_name);
        const type = makeElement("p",
            service.service_type === "ambulance" ? "Ambulance" : "Hospital");
        const address = makeElement("p", service.address || "Address not available");
        const description = makeElement("p", service.description || "");
        const phone = document.createElement("a");

        phone.href = "tel:" + service.phone;
        phone.textContent = "Call: " + service.phone;

        card.append(title, type, address, description, phone);
        results.appendChild(card);
    });
}

async function loadEmergencyServices() {
    message.textContent = "Loading emergency services...";
    results.replaceChildren();

    const q = document.getElementById("emergencyQuery").value.trim();
    const type = document.getElementById("emergencyType").value;

    const params = new URLSearchParams();
    if (q) params.set("q", q);
    if (type) params.set("service_type", type);

    try {
        const response = await fetch(
            "/api/emergency-services?" + params.toString()
        );

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || "Could not load services");
        }

        renderEmergencyServices(data);
    } catch (error) {
        message.textContent = error.message;
    }
}

form.addEventListener("submit", event => {
    event.preventDefault();
    loadEmergencyServices();
});

loadEmergencyServices();
