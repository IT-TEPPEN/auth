type TPropsSubmit = {
  children: React.ReactNode;
  isSending?: boolean;
};

export function UI_Form_Submit(props: TPropsSubmit) {
  return (
    <button
      type="submit"
      className="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-xs text-sm font-medium text-white bg-blue-500 hover:bg-blue-600 focus:outline-hidden focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:bg-gray-300"
      disabled={props.isSending}
    >
      {props.isSending ? "送信中..." : props.children}
    </button>
  );
}
