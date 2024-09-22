function registerSubmit(event){
    event.preventDefault(); 
    // Capture the form data
    const form = document.getElementById('register-form');
    const formData = new FormData(form);
  
    // Send the form data using fetch
    fetch('/register', {
      method: 'POST',
      body: formData,
    })
      .then(response => response.json()) // Assuming the response is JSON
      .then(data => {
        // Handle the response data
       alert(data);
      })
      .catch(error => {
        console.error('Error:', error);
      });
}

function loginSubmit(event){
    event.preventDefault(); 
    // Capture the form data
    const form = document.getElementById('login-form');
    const formData = new FormData(form);
  
    // Send the form data using fetch
    fetch('/login', {
      method: 'POST',
      body: formData,
    })
      .then(response => response.text()) // Assuming the response is JSON
      .then(data => {
        // Handle the response data
       alert(data);
      })
      .catch(error => {
        console.error('Error:', error);
      });
}
