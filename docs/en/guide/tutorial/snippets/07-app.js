const button = document.querySelector("#greet-button");
const greeting = document.querySelector("#greeting");
let clicks = 0;

if (button && greeting) {
    button.addEventListener("click", () => {
        clicks += 1;
        greeting.textContent = `Button clicked ${clicks} times.`;
    });
}
