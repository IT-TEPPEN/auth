export type TFormSignIn = {
  email: string;
  password: string;
};

export type TFormSignUp = {
  email: string;
  password: string;
  confirmPassword: string;
};

export type TFormPasswordUpdate = {
  password: string;
  newPassword: string;
  newPasswordConfirm: string;
};

export type TFormPasswordUpdateNoSignIn = {
  password: string;
  confirmPassword: string;
};

export type TFormForgotPasssword = {
  email: string;
};
