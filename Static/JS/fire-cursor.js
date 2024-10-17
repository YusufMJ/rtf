// Add this at the beginning of your file
document.body.style.cursor = 'none';

const coords = { x: 0, y: 0 };
const circles = document.querySelectorAll(".circle");

const colors = [
  "#FFC0CB",
  "#FFB6C1",
  "#FF69B4",
  "#FF1493",
  "#DB7093",
  "#C71585",
  "#FF66CC",
  "#FF4DA6",
  "#FF0080",
  "#FF007F",
  "#FF355E",
  "#FF33CC",
  "#FF00FF",
  "#FF00CC",
  "#FF0099",
  "#FF1476",
  "#FF007C",
  "#FF0055",
  "#FF0044",
  "#FF0033",
  "#FF0022",
  "#FF0011"
];

const hoverColors = [
  "#00ffff",
  "#00f2ff",
  "#00e6ff",
  "#00d9ff",
  "#00ccff",
  "#00bfff",
  "#00b3ff",
  "#00a6ff",
  "#0099ff",
  "#008cff",
  "#0080ff",
  "#0073ff",
  "#0066ff",
  "#0059ff",
  "#004cff",
  "#0040ff",
  "#0033ff",
  "#0026ff",
  "#0019ff",
  "#000dff",
  "#0000ff"
];

let isHovering = false;

circles.forEach(function (circle, index) {
  circle.x = 0;
  circle.y = 0;
  circle.style.backgroundColor = colors[index % colors.length];
});

// Update mouse coordinates on mouse move
window.addEventListener("mousemove", function(e){
  coords.x = e.clientX;
  coords.y = e.clientY;
});

// Add hover effect
const hoverElements = document.querySelectorAll('a, button, input, .radio-group span');

hoverElements.forEach((elem) => {
  elem.addEventListener('mouseenter', () => {
    isHovering = true;
    elem.style.cursor = 'none';
  });
  
  elem.addEventListener('mouseleave', () => {
    isHovering = false;
  });
});

function animateCircles() {
  let x = coords.x;
  let y = coords.y;
  
  circles.forEach(function (circle, index) {
    if (isHovering) {
      circle.style.left = x - 8 + "px";
      circle.style.top = y - 8 + "px";
      circle.style.scale = ((circles.length - index) / circles.length) * 1.2;  
      circle.style.backgroundColor = hoverColors[index % hoverColors.length]; 
    } else {
      circle.style.left = x - 8 + "px";
      circle.style.top = y - 8 + "px";
      circle.style.scale = (circles.length - index) / circles.length;
      circle.style.backgroundColor = colors[index % colors.length];
    }
    
    circle.x = x;
    circle.y = y;

    const nextCircle = circles[index + 1] || circles[0];
    x += (nextCircle.x - x) * (isHovering ? 0.15 : 0.3);  
    y += (nextCircle.y - y) * (isHovering ? 0.15 : 0.3);
  });
 
  requestAnimationFrame(animateCircles);
}

animateCircles();
