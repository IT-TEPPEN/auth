export function UI_Icon_CircleFrame(props: React.JSX.IntrinsicElements["div"]) {
  const { className, ...properties } = props;

  return (
    <div
      {...properties}
      className="grid place-items-center h-8 w-8 rounded-full hover:bg-gray-800 hover:text-white duration-200 overflow-hidden hover:cursor-pointer"
    />
  );
}
