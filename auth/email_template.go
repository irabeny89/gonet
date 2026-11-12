package auth

import (
	"fmt"
	"time"
)

func otpEmail(otp string, expDur time.Duration) string {
	dur := expDur.Minutes()
	return fmt.Sprintf(`<!DOCTYPE html>
	<html lang="en">
	<head>
    <meta charset="UTF-8">
    <title>Your Verification Code</title>
	</head>
	<body style="margin: 0; padding: 0; background-color: #f4f4f4; font-family: Arial, sans-serif;">

    <!-- Container to center the card -->
    <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color: #f4f4f4;">
        <tr>
            <td align="center" style="padding: 20px 0;">

                <!-- Main Card Container -->
                <table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="background-color: #ffffff; border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,0.05);">

                    <!-- Header Section -->
                    <tr>
                        <td align="center" style="padding: 30px 40px;">
                            <!-- Logo Placeholder - Replace src with your actual logo URL -->
                            <img src="https://via.placeholder.com/180x50?text=YOUR+LOGO" alt="Logo" width="180" height="50" style="display: block; outline: none;">
                        </td>
                    </tr>

                    <!-- Message Section -->
                    <tr>
                        <td align="center" style="padding-bottom: 30px;">
                            <h1 style="margin: 0 0 10px 0; color: #333333; font-size: 24px; letter-spacing: -0.5px;">Verify your email</h1>

                            <p style="margin: 0 0 20px 0; color: #666666; line-height: 1.6; font-size: 16px;">
                                Thank you for signing up! To activate your account, please use the code below to verify your email address.
                            </p>

                            <!-- CODE BOX SECTION -->
                            <table role="presentation" width="280" cellpadding="0" cellspacing="0" border="0">
                                <tr>
                                    <td align="center" style="background-color: #333333; padding: 15px;">
                                        <!-- REPLACE THE CODE BELOW WITH YOUR ACTUAL OTP VARIABLE -->
                                        <div id="otp-code" class="otp-display" style="font-size: 48px; font-weight: bold; color: #ffffff; letter-spacing: 8px; line-height: 1.2;">
                                            %s
                                        </div>
                                    </td>
                                </tr>
                                <!-- Optional: Footer text for code box -->
                                <tr>
                                    <td align="center" style="padding-top: 10px; color: #888888; font-size: 12px;">
                                        Valid for the next %f minutes
                                    </td>
                                </tr>
                            </table>

                        </td>
                    </tr>

                    <!-- Footer / Legal -->
                    <tr>
                        <td align="center" style="padding-top: 40px; padding-bottom: 20px;">
                            <p style="margin: 0; color: #999999; font-size: 12px;">
                                This is an automated message. If you did not request this verification, please ignore this email.
                            </p>
                            <br>
                            <!-- Social Icons Placeholder -->
                            <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                                <tr>
                                    <td align="center" style="padding-top: 10px;">
                                        <span style="color: #999999; font-size: 14px;">© 2026 Gateman Auth</span>
                                    </td>
                                </tr>
                            </table>
                        </td>
                    </tr>

                </table>

            </td>
        </tr>
    </table>

	</body>
	</html>`, otp, dur)
}
