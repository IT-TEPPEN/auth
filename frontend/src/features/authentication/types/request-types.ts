export type TRequestPatchPassword = {
  password: string;
  new_password: string;
};

export type TRequestPostSendMail = {
  email: string;
};

export type TRequestValidateCode = {
  code: string;
};

export type TRequestPostSignUp = {
  email: string;
  password: string;
};

export type TRequestPostSignIn = {
  email: string;
  password: string;
};

export type TRequestValidateEmail = {
  code: string;
};

export type TRequestResetPassword = {
  password: string;
};
