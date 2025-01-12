function register() {
    const mainElement = document.querySelector('.page-content');

    mainElement.innerHTML = '';
    
    mainElement.innerHTML = `
        <div class="form middle">
            <div class="content-area">
                <h1>Register</h1> 
                <form onsubmit="registerSubmit(event)" id="register-form" class="form-styling">
                    <div class="input-row">
                        <div class="input-group">
                            <label for="username">Username</label>
                            <input id="username" name="nick-name" type="text" placeholder="Enter your username" autocomplete="nickname">
                        </div>
                        <div class="input-group">
                            <label for="firstname">First Name</label>
                            <input id="firstname" name="first-name" type="text" placeholder="Enter your first name" autocomplete="given-name">
                        </div>
                    </div>
                    <div class="input-row">
                        <div class="input-group">
                            <label for="lastname">Last Name</label>
                            <input id="lastname" name="last-name" type="text" placeholder="Enter your last name" autocomplete="family-name">
                        </div>
                        <div class="input-group">
                            <label for="email">Email</label>
                            <input id="email" name="email" type="email" placeholder="Enter your email" autocomplete="email">
                        </div>
                    </div>
                    <div class="input-row">
                        <div class="input-group">
                            <label for="age">Age</label>
                            <input id="age" name="age" type="text" placeholder="Enter your age" autocomplete="age">
                        </div>
                        <div class="input-group">
                            <label>Gender</label>
                            <div class="radio-group">
                                <label>
                                    <input type="radio" name="gender" value="male">
                                    <span>Male</span>
                                </label>
                                <label>
                                    <input type="radio" name="gender" value="female">
                                    <span>Female</span>
                                </label>
                            </div>
                        </div>
                    </div>
                    <div class="input-row">
                        <div class="input-group">
                            <label for="password">Password</label>
                            <input id="password" name="password" type="password" placeholder="Enter your password" autocomplete="new-password">
                        </div>
                        <div class="input-group">
                            <label for="confirm-password">Confirm Password</label>
                            <input id="confirm-password" name="confirm-password" type="password" placeholder="Confirm your password" autocomplete="new-password">
                        </div>
                    </div>
                    <div class="secondary-color" id="error_field"></div>
                    <button type="submit" class="button">
                        <span></span>
                        <span></span>
                        <span></span>
                        <span></span>
                        Sign Up
                    </button>
                    <div style="color:white;" class="group-input secondary-color"> 
                        Already have an account? <a href="/signin" data-link>Login</a>
                    </div>
                </form>
            </div>
        </div>
    `;
    
    UpdateClickListeners();
}
