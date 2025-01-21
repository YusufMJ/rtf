function registerSubmit(event){
    event.preventDefault(); 

    const form = document.getElementById('register-form');
    const formData = new FormData(form);
  
    fetch('/register', {
      method: 'POST',
      body: formData,
    })
      .then(response => response.json()) 
      .then(data => {
        if (!data.success){
          document.getElementById("error_field").innerText = data.error_message
          return
        }
        // document.getElementById("error_field").innerText = "registered!";
        // alert("registred!")
        navigateTo('/signin');
        UpdateClickListeners();
        // form.reset();
        // console.log(data);
      })
      .catch(error => {
        console.error('Error:', error);
      });
}

function loginSubmit(event){
    event.preventDefault(); 
    const form = document.getElementById('login-form');
    const formData = new FormData(form);
  
    fetch('/login', {
      method: 'POST',
      body: formData,
    })
      .then(response => response.json())
      .then(data => {
        if (data.message){
          showHeader(true)
          navigateTo('/')
          document.getElementById("error_field_lg").innerText = ""
          document.getElementById('chatListContainer').classList.remove('hidden');
          initializeWebSocket();
          
        }else{
          document.getElementById("error_field_lg").innerText = data.error_message
        }
      })
      .catch(error => {
        console.error('Error:', error);
        
      });
}

function postSubmit(event){
  event.preventDefault(); 
  const form = document.getElementById('post-form');
  const formData = new FormData(form);

  fetch('/createpost', {
    method: 'POST',
    body: formData,
  })
    .then(response => response.json()) 
    .then(data => {
      if (!data.success){
        document.getElementById("error_field_cp").innerText = data.error_message
        return
      }
      document.getElementById("error_field_cp").innerText = "post created!"
      // alert("post created!")
      console.log(data);
      navigateTo('/post/'+data.post_id)
      UpdateClickListeners();
      updateHoverEffect();
      // form.reset();
      // checkboxReset();
    })
    .catch(error => {
      console.error('Error:', error);
    });
}

function commentSubmit(event){
  event.preventDefault(); 
  const form = document.getElementById('comment_form');
  const formData = new FormData(form);

  fetch('/addcomment', {
    method: 'POST',
    body: formData,
  })
    .then(response => response.json()) 
    .then(data => {
      if (!data.success){
        document.getElementById("error_field_cp").innerText = data.error_message
        console.log(data)
        return
      }
      document.getElementById("error_field_cp").innerText = "";

      const commentInput = document.getElementById("post-comment");
      if (commentInput) {
        commentInput.value = "";
      }
    })
    .catch(error => {
      console.error('Error:', error);
    });
}

function checkboxReset(){
  document.querySelectorAll('.checkbox-label').forEach(checkbox => {
    checkbox.classList.remove('checked')
  });
}