using System.Reflection;

namespace Whatsmeow.NET.Tests;

public sealed class UpstreamMethodInventoryTests
{
    [Fact]
    public void Inventory_ExposedMethodsExistOnPublicClient()
    {
        var methods = typeof(WhatsmeowClient).GetMethods(BindingFlags.DeclaredOnly | BindingFlags.Instance | BindingFlags.Public)
            .Select(method => method.Name)
            .ToHashSet(StringComparer.Ordinal);
        var rows = File.ReadLines(Path.Combine(AppContext.BaseDirectory, "upstream-methods.tsv")).Skip(1);
        foreach (var row in rows)
        {
            var fields = row.Split('\t');
            if (fields[1] is "pending" or "excluded")
            {
                continue;
            }

            foreach (var binding in fields[2].Split(';', StringSplitOptions.TrimEntries))
            {
                Assert.True(methods.Contains(binding), $"Inventory method {fields[0]} refers to missing public API {binding}.");
            }
        }
    }
}
