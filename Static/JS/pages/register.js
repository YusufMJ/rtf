function register() {
    const mainElement = document.querySelector('.page-content'); 

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = ` 
            <div class="form middle">
                <div class="content-area">
                    <h1>Register</h1> 
                    <form onsubmit="registerSubmit(event)" id="register-form">
                           <div class="group-input">
                        <input name="nick-name" type="text" value="malkhuza" autocomplete="nickname">
                        <input name="first-name" type="text" value="marwa" autocomplete="given-name">
                    </div>
                    <div class="group-input">
                        <input name="last-name" type="text" value="alkhuzaei" autocomplete="family-name">
                        <input name="email" type="text" value="m@gmail.com" autocomplete="email">
                    </div>
                    <div class="group-input">
                        <input name="age" type="text" value="20" autocomplete="age">
                        <input name="gender" type="text" value="female" autocomplete="gender">
                    </div>
                    <div class="group-input">
                        <input name="password" type="password" value="Abc1234*" autocomplete="new-password">
                        <input name="confirm-password" type="password" value="Abc1234*" autocomplete="new-password"> <br>
                    </div>

                        <div class="secondary-color" id="error_field"></div>
                        <button type="submit" id="btn">Sign Up</button>
                        <div class="group-input secondary-color"> 
                        have an account? <a href="/signin" data-link>login</a>
                        </div>
                    </form>
                </div>
            </div>
        `;
        
        UpdateClickListeners();
}