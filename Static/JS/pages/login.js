function login() {
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = ` 
            <div class="form middle">
                <div class="content-area">
                    <h1>Login</h1> 
                    <form onsubmit="loginSubmit(event)" id="login-form">
                        <div class="group-input">
                            <input name="nick-name" type="text" value="malkhuza">
                            
                        </div>
                        <div class="group-input">
                            <input name="password" type="password" value="marwa">
                        </div>
                        <button type="submit" id="btn" class="button">
  <div class="neon">
    <div class="gradient">
    </div>
  </div>
  <div class="border">
    <div class="gradient"></div>
  </div>
  <div class="content">
    Login
  </div>
</button>
                        
                        <div class="group-input secondary-color"> 
                        Don't have an account? <a href="/signup" data-link>signup</a>
                        </div>
                    </form>
                </div>
            </div>
        `;
        
        UpdateClickListeners();
}

