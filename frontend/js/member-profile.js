
const memberForm = document.getElementById("memberProfileForm");
const memberMessage = document.getElementById("memberMessage");

memberForm.addEventListener("submit", function (event) {
    event.preventDefault();

    const memberType = document.getElementById("memberType").value;
    const degree = document.getElementById("degree").value.trim();
    const qualifications = document.getElementById("qualifications").value.trim();
    const specialty = document.getElementById("specialty").value.trim();
    const experienceValue = document.getElementById("experience").value;
    const workplaceName = document.getElementById("workplaceName").value.trim();
    const workplaceType = document.getElementById("workplaceType").value;
    const consultationFeeValue = document.getElementById("consultationFee").value;
    const assistantPhone = document.getElementById("assistantPhone").value.trim();
    const availableTimes = document.getElementById("availableTimes").value.trim();

    memberMessage.style.color = "red";
    memberMessage.textContent = "";

    if (!["doctor", "nurse", "midwife"].includes(memberType)) {
        memberMessage.textContent = "Please select a valid member type.";
        return;
    }

    const experience = Number(experienceValue);

    if (experienceValue === "" ||
        !Number.isInteger(experience) ||
        experience < 0 || experience > 80) {
        memberMessage.textContent = "Enter valid experience (0-80 years).";
        return;
    }

    if (assistantPhone && !/^01[0-9]{9}$/.test(assistantPhone)) {
        memberMessage.textContent = "Enter a valid 11-digit assistant phone number.";
        return;
    }

    if (consultationFeeValue !== "") {
        const fee = Number(consultationFeeValue);

        if (!Number.isFinite(fee) || fee < 0 || fee > 99999999.99) {
            memberMessage.textContent = "Enter a valid consultation fee.";
            return;
        }
    }

    const profileData = {
        member_type: memberType,
        degree: degree,
        qualifications: qualifications,
        specialty: specialty,
        experience_years: experience,
        workplace_name: workplaceName,
        workplace_type: workplaceType,
        consultation_fee: consultationFeeValue === ""
            ? null : Number(consultationFeeValue),
        assistant_phone: assistantPhone,
        available_times: availableTimes
    };

    console.log("Validated member profile:", profileData);

    memberMessage.style.color = "green";
    memberMessage.textContent =
        "Validation successful! Backend integration is pending.";
});
