function login() {
    const mainElement = document.querySelector('.page-content');

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = `
        <div class="form middle">
            <div class="content-area">
                <h1>Login</h1> 
                <form onsubmit="loginSubmit(event)" id="login-form" class="form-styling">
                    <div class="input-row">
                        <div class="input-group">
                            <label for="username">Username</label>
                            <input id="username" name="nick-name" type="text" placeholder="Enter your username" autocomplete="username">
                        </div>
                        <div class="input-group">
                            <label for="password">Password</label>
                            <input id="password" name="password" type="password" placeholder="Enter your password" autocomplete="current-password">
                        </div>
                    </div>
                    <div class="secondary-color" id="error_field_lg"></div>
                    <button type="submit" class="button">
                        <span></span>
                        <span></span>
                        <span></span>
                        <span></span>
                        Login
                    </button>
                    <div style="color:white;" class="group-input secondary-color"> 
                        Don't have an account? <a href="/signup" data-link>Sign Up</a>
                    </div>
                </form>
            </div>
        </div>
    `;
    
    UpdateClickListeners();
}
