function login() {
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = ` <div class="auth-container">
            <div class="form">
                <div class="content-area">
                    <h1>Login</h1> 
                    <form onsubmit="loginSubmit(event)" id="login-form">
                        <div class="group-input">
                            <input name="nick-name" type="text" value="malkhuza">
                            
                        </div>
                        <div class="group-input">
                            <input name="password" type="password" value="marwa">
                        </div>
                        <button type="submit" id="btn">Sign Up</button>
                    </form>
                </div>
            </div>
        </div>`;
}