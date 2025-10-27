function toggleCard(button) {
  const card = button.closest(".card");

  if (card.classList.contains("collapsed")) {
    // Expand the card
    card.classList.remove("collapsed");
    button.textContent = "Show less";
  } else {
    // Collapse the card
    card.classList.add("collapsed");
    button.textContent = "Read more...";
  }
}

// Initialize all cards as collapsed on page load
document.addEventListener("DOMContentLoaded", function () {
  const cards = document.querySelectorAll(".card");
  cards.forEach((card) => {
    card.classList.add("collapsed");
  });
});
