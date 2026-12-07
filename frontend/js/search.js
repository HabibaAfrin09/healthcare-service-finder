const searchForm = document.getElementById("searchForm");
const searchResults = document.getElementById("searchResults");
const searchMessage = document.getElementById("searchMessage");

function createDetail(label, value) {
    const p = document.createElement("p");
    const strong = document.createElement("strong");

    strong.textContent = label + ": ";
    p.appendChild(strong);
    p.appendChild(
        document.createTextNode(
            value === null || value === undefined || value === ""
                ? "Not specified"
                : String(value)
        )
    );

    return p;
}

function showResults(members) {
    searchResults.replaceChildren();

    if (!Array.isArray(members) || members.length === 0) {
        searchMessage.textContent = "No verified professionals found.";
        return;
    }

    searchMessage.textContent = `${members.length} professional(s) found.`;

    members.forEach(member => {
        const card = document.createElement("div");
        card.className = "search-card";

        const name = document.createElement("h3");
        name.textContent = member.full_name || "Unknown professional";

        const verified = document.createElement("p");
        verified.className = "verified-label";
        verified.textContent = "\u2713 Verified Professional";

        card.appendChild(name);
        card.appendChild(verified);
        card.appendChild(createDetail("Type", member.member_type));
        card.appendChild(createDetail("Degree", member.degree));
        card.appendChild(createDetail("Specialty", member.specialty));
        card.appendChild(createDetail(
            "Experience",
            `${member.experience_years ?? 0} years`
        ));
        card.appendChild(createDetail("Workplace", member.workplace_name));
        card.appendChild(createDetail("District", member.district));
        card.appendChild(createDetail(
            "Consultation Fee",
            member.consultation_fee == null
                ? "Not specified"
                : `\u09F3${member.consultation_fee}`
        ));

        const profileLink = document.createElement("a");
        profileLink.className = "profile-link";
        profileLink.href = `/public-profile.html?id=${encodeURIComponent(member.id)}`;
        profileLink.textContent = "View Profile";
        card.appendChild(profileLink);

        searchResults.appendChild(card);
    });
}

async function searchMembers() {
    const query = document.getElementById("searchQuery").value.trim();
    const memberType = document.getElementById("memberTypeFilter").value;
    const specialty = document.getElementById("specialtyFilter").value.trim();
    const district = document.getElementById("districtFilter").value.trim();

    const params = new URLSearchParams();

    if (query) params.set("q", query);
    if (memberType) params.set("member_type", memberType);
    if (specialty) params.set("specialty", specialty);
    if (district) params.set("district", district);

    searchMessage.textContent = "Searching...";
    searchResults.replaceChildren();

    try {
        const response = await fetch(
            `/api/members/search?${params.toString()}`
        );

        if (!response.ok) {
            throw new Error("Search request failed");
        }

        const members = await response.json();
        showResults(members);
    } catch (error) {
        searchMessage.textContent = "Unable to load professionals.";
        console.error("Search error:", error);
    }
}

searchForm.addEventListener("submit", function(event) {
    event.preventDefault();
    searchMembers();
});

searchMembers();

