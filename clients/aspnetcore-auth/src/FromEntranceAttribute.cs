using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.ModelBinding;
using Microsoft.AspNetCore.Mvc.ModelBinding.Validation;

namespace Teppen.AspNetCore.Auth;

/// <summary>Gives controllers and Razor Pages who makes the request.</summary>
[AttributeUsage(AttributeTargets.Class, Inherited = false)]
internal sealed class FromEntranceAttribute : ModelBinderAttribute
{
    public FromEntranceAttribute() : base(typeof(WhoBinder)) =>
        // Else [ApiController] reads it from the body.
        BindingSource = BindingSource.Special;
}

internal sealed class WhoBinder : IModelBinder
{
    public Task BindModelAsync(ModelBindingContext bindingContext)
    {
        var principal = bindingContext.HttpContext.User;
        var type = bindingContext.ModelType;
        Who who = type == typeof(Person) ? WhoIdentity.Find<Person>(principal)
            : type == typeof(SystemUser) ? WhoIdentity.Find<SystemUser>(principal)
            : WhoIdentity.Find<Who>(principal);
        bindingContext.ValidationState[who] = new ValidationStateEntry { SuppressValidation = true };
        bindingContext.Result = ModelBindingResult.Success(who);
        return Task.CompletedTask;
    }
}
