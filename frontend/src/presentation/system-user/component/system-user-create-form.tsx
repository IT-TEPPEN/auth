import { useSystemUserUsecase } from "@/di/usecase-context";
import { zodResolver } from "@hookform/resolvers/zod";
import { usePathname, useRouter } from "@/infrastructure/share/lib/navigation";
import { useForm, useFieldArray, Controller } from "react-hook-form";
import { z } from "zod";

const schema = z.object({
  username: z.string().min(1, "Username is required"),
  applicationUrls: z.array(
    z.object({
      url: z.string().url("Invalid URL format"),
    })
  ),
});

type TSchema = z.infer<typeof schema>;

export function P_SystemUser_CreateForm() {
  const {
    register,
    handleSubmit,
    control,
    formState: { errors },
  } = useForm<TSchema>({
    resolver: zodResolver(schema),
    defaultValues: {
      username: "",
      applicationUrls: [],
    },
  });

  const { fields, append, remove } = useFieldArray({
    name: "applicationUrls",
    control,
  });
  const usecase = useSystemUserUsecase();
  const pathname = usePathname();
  const router = useRouter();

  const handleCreate = (data: TSchema) => {
    usecase.create({
      username: data.username,
      applicationUrls: data.applicationUrls.map((item) => item.url),
      applications: [],
    });
  };

  return (
    <div className="flex flex-col gap-8 p-8 w-full">
      <h2 className="text-lg font-bold">Create New User</h2>
      <form
        className="flex flex-col gap-4"
        onSubmit={handleSubmit(handleCreate)}
      >
        <div>
          <label className="block text-sm font-medium mb-1">Username</label>
          <input
            className="w-full border border-gray-300 rounded-sm px-3 py-2"
            type="text"
            {...register("username")}
          />
          {errors.username && (
            <p className="text-red-500 text-sm">{errors.username.message}</p>
          )}
        </div>

        <div>
          <label className="block text-sm font-medium mb-1">
            Application URLs
          </label>
          {fields.map((field, index) => (
            <div key={field.id}>
              <Controller
                name={`applicationUrls.${index}.url`}
                control={control}
                render={({ field }) => (
                  <input
                    className="w-full border border-gray-300 rounded-sm px-3 py-2"
                    {...field}
                    placeholder="Name"
                  />
                )}
              />
              {errors.applicationUrls?.[index]?.url && (
                <p className="text-red-500 text-sm">
                  {errors.applicationUrls[index]!.url!.message}
                </p>
              )}
              <button type="button" onClick={() => remove(index)}>
                Remove
              </button>
            </div>
          ))}

          <button
            type="button"
            onClick={() => append({ url: "" })}
            className="bg-green-500 text-white px-4 py-2 rounded-sm"
          >
            Add URL
          </button>
          {errors.applicationUrls && (
            <p className="text-red-500 text-sm">
              {errors.applicationUrls.message}
            </p>
          )}
        </div>

        <div className="flex justify-end">
          <button
            type="button"
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();
              router.push(pathname);
            }}
            className="bg-gray-300 text-gray-700 px-4 py-2 rounded-sm mr-2"
          >
            Cancel
          </button>
          <button
            type="submit"
            className="bg-blue-500 text-white px-4 py-2 rounded-sm"
          >
            Create
          </button>
        </div>
      </form>
    </div>
  );
}
