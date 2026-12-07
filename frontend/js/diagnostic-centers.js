const diagnosticResults = document.getElementById("diagnosticResults");
const diagnosticMessage = document.getElementById("diagnosticMessage");

async function loadDiagnosticCenters(query = "", district = "") {
    diagnosticResults.innerHTML = "";
    diagnosticMessage.textContent = "Loading diagnostic centers...";

    try {
        const response = await fetch(
            "/api/diagnostic-centers?q=" + encodeURIComponent(query) + "&district=" + encodeURIComponent(district)
        );
        const centers = await response.json();

        if (!response.ok) {
            throw new Error(centers.error || "Could not load diagnostic centers.");
        }

        if (!centers.length) {
            diagnosticMessage.textContent = "No diagnostic centers found.";
            return;
        }

        diagnosticMessage.textContent = centers.length + " diagnostic center(s) found.";

        centers.forEach(center => {
            const card = document.createElement("article");
            card.className = "center-card";

            const title = document.createElement("h3");
            title.textContent = center.name;

            const address = document.createElement("p");
            address.textContent = "Address: " + center.address;

            const phone = document.createElement("p");
            phone.textContent = "Phone: " + (center.phone || "Not available");

            const email = document.createElement("p");
            email.textContent = "Email: " + (center.email || "Not available");

            const description = document.createElement("p");
            description.textContent = center.description || "";

            const button = document.createElement("button");
            button.className = "details-button";
            button.textContent = "View Tests and Prices";
            button.addEventListener("click", () => loadCenterDetails(center.id, card));

            const districtText = document.createElement("p");
            districtText.textContent = "District: " + (center.district || "Not specified");

            card.append(title, address, districtText, phone, email, description, button);
            diagnosticResults.appendChild(card);
        });
    } catch (error) {
        diagnosticMessage.textContent = error.message;
    }
}

async function loadCenterDetails(id, card) {
    const oldDetails = card.querySelector(".center-details");
    if (oldDetails) {
        oldDetails.remove();
        return;
    }

    try {
        const response = await fetch("/api/diagnostic-centers/" + id);
        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || "Could not load center details.");
        }

        const details = document.createElement("div");
        details.className = "center-details";

        const heading = document.createElement("h4");
        heading.textContent = "Available Tests and Prices";
        details.appendChild(heading);

        if (!result.tests || result.tests.length === 0) {
            const empty = document.createElement("p");
            empty.textContent = "No test prices have been added yet.";
            details.appendChild(empty);
        } else {
            const table = document.createElement("table");
            table.className = "test-table";
            const thead = document.createElement("thead");
            thead.innerHTML = "<tr><th>Test</th><th>Description</th><th>Price (BDT)</th></tr>";
            const tbody = document.createElement("tbody");

            result.tests.forEach(test => {
                const row = document.createElement("tr");
                [test.test_name, test.description || "—", Number(test.price).toFixed(2)].forEach(value => {
                    const cell = document.createElement("td");
                    cell.textContent = value;
                    row.appendChild(cell);
                });
                tbody.appendChild(row);
            });

            table.append(thead, tbody);
            details.appendChild(table);
        }

        card.appendChild(details);
    } catch (error) {
        alert(error.message);
    }
}

document.getElementById("diagnosticSearchForm").addEventListener("submit", event => {
    event.preventDefault();
    loadDiagnosticCenters(
        document.getElementById("diagnosticQuery").value.trim(),
        document.getElementById("diagnosticDistrict").value.trim()
    );
});

loadDiagnosticCenters();

