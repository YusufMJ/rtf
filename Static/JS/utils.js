let isHovering = false;

function updateHoverEffect() {
    const hoverElements = document.querySelectorAll('a, button, input, .radio-group span, textarea');
  
    hoverElements.forEach((elem) => {
      elem.removeEventListener('mouseenter', handleMouseEnter);
      elem.removeEventListener('mouseleave', handleMouseLeave);
    });
  
    hoverElements.forEach((elem) => {
      elem.addEventListener('mouseenter', handleMouseEnter);
      elem.addEventListener('mouseleave', handleMouseLeave);
    });
}

function handleMouseEnter() {
  isHovering = true;
}

function handleMouseLeave() {
  isHovering = false;
}
